import cv2

from .image import DecodedImage


def detect_faces(decoded: DecodedImage, detector) -> list[dict]:
    if detector.empty():
        raise RuntimeError("OpenCV face model unavailable")
    gray = cv2.cvtColor(decoded.image, cv2.COLOR_BGR2GRAY)
    boxes = detector.detectMultiScale(
        gray, scaleFactor=1.1, minNeighbors=5, minSize=(24, 24)
    )
    return [
        {
            "top_row": round(float(y) / decoded.height, 6),
            "left_col": round(float(x) / decoded.width, 6),
            "bottom_row": round(float(y + box_height) / decoded.height, 6),
            "right_col": round(float(x + box_width) / decoded.width, 6),
        }
        for x, y, box_width, box_height in boxes
    ]
