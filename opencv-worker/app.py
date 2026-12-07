import cv2
import numpy as np
from fastapi import FastAPI, HTTPException, Request

app = FastAPI(title="SmartBrain OpenCV Face Detector")
detector = cv2.CascadeClassifier(
    cv2.data.haarcascades + "haarcascade_frontalface_default.xml"
)
MAX_IMAGE_BYTES = 10 * 1024 * 1024
ALLOWED_CONTENT_TYPES = {"image/jpeg", "image/png", "image/webp"}


@app.get("/health")
def health():
    if detector.empty():
        raise HTTPException(503, "OpenCV model unavailable")
    return {"status": "ok", "provider": "opencv-haar"}


@app.post("/detect")
async def detect(request: Request):
    if detector.empty():
        raise HTTPException(503, "OpenCV model unavailable")
    content_type = request.headers.get("content-type", "").split(";")[0].strip().lower()
    if content_type not in ALLOWED_CONTENT_TYPES:
        raise HTTPException(415, "Upload a JPG, PNG or WebP image")

    raw = bytearray()
    async for chunk in request.stream():
        raw.extend(chunk)
        if len(raw) > MAX_IMAGE_BYTES:
            raise HTTPException(413, "Image exceeds 10 MB")

    if not raw:
        raise HTTPException(400, "Image file is empty")
    image = cv2.imdecode(np.frombuffer(raw, dtype=np.uint8), cv2.IMREAD_COLOR)
    if image is None:
        raise HTTPException(415, "The uploaded file is not a supported image")

    height, width = image.shape[:2]
    if width < 32 or height < 32 or width * height > 25_000_000:
        raise HTTPException(413, "Image dimensions outside supported limits")

    gray = cv2.cvtColor(image, cv2.COLOR_BGR2GRAY)
    brightness = float(cv2.mean(gray)[0])
    contrast = float(cv2.meanStdDev(gray)[1][0][0])
    sharpness = float(cv2.Laplacian(gray, cv2.CV_64F).var())
    quality_notes = []
    if brightness < 55:
        quality_notes.append("Image may be too dark.")
    elif brightness > 210:
        quality_notes.append("Image may be overexposed.")
    if contrast < 25:
        quality_notes.append("Image has low contrast.")
    if sharpness < 50:
        quality_notes.append("Image may be soft or out of focus.")
    quality = {
        "brightness": round(brightness, 1),
        "contrast": round(contrast, 1),
        "sharpness": round(sharpness, 1),
        "assessment": "needs_attention" if quality_notes else "looks_usable",
        "notes": quality_notes,
        "method": "grayscale-statistics-and-laplacian-variance",
    }
    boxes = detector.detectMultiScale(
        gray, scaleFactor=1.1, minNeighbors=5, minSize=(24, 24)
    )
    faces = [
        {
            "top_row": round(float(y) / height, 6),
            "left_col": round(float(x) / width, 6),
            "bottom_row": round(float(y + box_height) / height, 6),
            "right_col": round(float(x + box_width) / width, 6),
        }
        for x, y, box_width, box_height in boxes
    ]
    return {"faces": faces, "image_width": width, "image_height": height, "model": "opencv-haar-cascade", "quality": quality}
