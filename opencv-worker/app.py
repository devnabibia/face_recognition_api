import hmac
import logging
import os
import threading
import uuid

import cv2
import pytesseract
from fastapi import Depends, FastAPI, HTTPException, Request
from starlette.concurrency import run_in_threadpool
from starlette.responses import JSONResponse

from analyzers.faces import detect_faces
from analyzers.image import ALLOWED_CONTENT_TYPES, MAX_IMAGE_BYTES, decode_image
from analyzers.objects import detect_objects, load_object_detector
from analyzers.ocr import extract_text
from analyzers.quality import inspect_quality

logging.basicConfig(level=logging.INFO)
logger = logging.getLogger("smartbrain.worker")

app = FastAPI(title="SmartBrain Vision Worker", version="2.1.0")
face_detector = cv2.CascadeClassifier(
    cv2.data.haarcascades + "haarcascade_frontalface_default.xml"
)
object_detector = load_object_detector()
object_detector_lock = threading.Lock()


def detect_objects_safely(image):
    with object_detector_lock:
        return detect_objects(image, object_detector)


@app.middleware("http")
async def security_response_headers(request: Request, call_next):
    request_id = request.headers.get("x-request-id", "").strip()
    if not request_id or len(request_id) > 100:
        request_id = str(uuid.uuid4())
    response = await call_next(request)
    response.headers["Cache-Control"] = "no-store"
    response.headers["Pragma"] = "no-cache"
    response.headers["X-Content-Type-Options"] = "nosniff"
    response.headers["X-Request-ID"] = request_id
    return response


@app.exception_handler(Exception)
async def unexpected_error_handler(request: Request, exc: Exception):
    logger.exception("Unhandled worker error")
    return JSONResponse(status_code=500, content={"detail": "Image analysis failed"})


def is_worker_authorized(expected: str, authorization: str) -> bool:
    expected = expected.strip()
    supplied = authorization[7:].strip() if authorization.lower().startswith("bearer ") else ""
    return bool(expected) and hmac.compare_digest(supplied.encode(), expected.encode())


async def require_worker_key(request: Request):
    expected = os.getenv("WORKER_API_KEY", "").strip()
    if not expected:
        raise HTTPException(503, "Worker authentication is not configured")
    if not is_worker_authorized(expected, request.headers.get("authorization", "")):
        raise HTTPException(401, "Worker authentication required")


@app.get("/health")
def health():
    if not os.getenv("WORKER_API_KEY", "").strip():
        raise HTTPException(503, "Worker authentication is not configured")
    if face_detector.empty():
        raise HTTPException(503, "OpenCV face model unavailable")
    capabilities = ["face_detection", "image_quality"]
    if object_detector is not None:
        capabilities.append("object_detection")
    try:
        pytesseract.get_tesseract_version()
        capabilities.append("ocr")
    except (pytesseract.TesseractNotFoundError, OSError):
        pass
    return {
        "status": "ok",
        "provider": "opencv-haar",
        "capabilities": capabilities,
        "auth_configured": bool(os.getenv("WORKER_API_KEY", "").strip()),
    }


async def read_image_request(request: Request):
    content_type = request.headers.get("content-type", "").split(";")[0].strip().lower()
    if content_type not in ALLOWED_CONTENT_TYPES:
        raise HTTPException(415, "Upload a JPG, PNG or WebP image")
    content_length = request.headers.get("content-length")
    if content_length:
        try:
            if int(content_length) > MAX_IMAGE_BYTES:
                raise HTTPException(413, "Image exceeds 10 MB")
        except ValueError as exc:
            raise HTTPException(400, "Invalid content length") from exc
    raw = bytearray()
    async for chunk in request.stream():
        raw.extend(chunk)
        if len(raw) > MAX_IMAGE_BYTES:
            raise HTTPException(413, "Image exceeds 10 MB")
    try:
        return decode_image(bytes(raw), content_type)
    except ValueError as exc:
        message = str(exc)
        status = 413 if "exceeds" in message or "dimensions" in message else 415
        if message == "Image file is empty":
            status = 400
        raise HTTPException(status, message) from exc


@app.post("/detect")
async def detect(request: Request, _: None = Depends(require_worker_key)):
    if face_detector.empty():
        raise HTTPException(503, "OpenCV face model unavailable")
    decoded = await read_image_request(request)
    try:
        faces, quality = await run_in_threadpool(
            lambda: (detect_faces(decoded, face_detector), inspect_quality(decoded))
        )
    except Exception as exc:
        logger.exception("Face analysis failed")
        raise HTTPException(503, "Face analysis is temporarily unavailable") from exc
    return {
        "faces": faces,
        "image_width": decoded.width,
        "image_height": decoded.height,
        "model": "opencv-haar-cascade",
        "quality": quality,
    }


@app.post("/objects")
async def objects(request: Request, _: None = Depends(require_worker_key)):
    if object_detector is None:
        raise HTTPException(503, "Object detection model is not installed")
    decoded = await read_image_request(request)
    try:
        detections = await run_in_threadpool(detect_objects_safely, decoded.image)
    except Exception as exc:
        logger.exception("Object detection failed")
        raise HTTPException(503, "Object detection is temporarily unavailable") from exc
    return {
        "objects": detections,
        "object_count": len(detections),
        "image_width": decoded.width,
        "image_height": decoded.height,
        "model": "MobileNet-SSD-VOC",
    }


@app.post("/ocr")
async def ocr(request: Request, _: None = Depends(require_worker_key)):
    decoded = await read_image_request(request)
    try:
        result = await run_in_threadpool(extract_text, decoded.image)
    except pytesseract.TesseractNotFoundError as exc:
        raise HTTPException(503, "OCR engine is not installed") from exc
    except RuntimeError as exc:
        logger.warning("OCR request failed: %s", type(exc).__name__)
        raise HTTPException(422, "Could not extract text from this image") from exc
    except Exception as exc:
        logger.exception("OCR processing failed")
        raise HTTPException(503, "OCR is temporarily unavailable") from exc
    return {
        **result,
        "image_width": decoded.width,
        "image_height": decoded.height,
    }
