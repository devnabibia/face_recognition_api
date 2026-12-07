import logging
import uuid

import cv2
from fastapi import FastAPI, HTTPException, Request
from starlette.concurrency import run_in_threadpool
from starlette.responses import JSONResponse

from analyzers.faces import detect_faces
from analyzers.image import ALLOWED_CONTENT_TYPES, MAX_IMAGE_BYTES, decode_image
from analyzers.quality import inspect_quality

logging.basicConfig(level=logging.INFO)
logger = logging.getLogger("smartbrain.worker")

app = FastAPI(title="SmartBrain Vision Worker", version="2.0.0")
face_detector = cv2.CascadeClassifier(
    cv2.data.haarcascades + "haarcascade_frontalface_default.xml"
)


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


@app.get("/health")
def health():
    if face_detector.empty():
        raise HTTPException(503, "OpenCV face model unavailable")
    return {
        "status": "ok",
        "provider": "opencv-haar",
        "capabilities": ["face_detection", "image_quality"],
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
async def detect(request: Request):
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
