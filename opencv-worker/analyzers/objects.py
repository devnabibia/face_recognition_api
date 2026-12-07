import os
from pathlib import Path

import cv2

LABELS = [
    "background", "aeroplane", "bicycle", "bird", "boat", "bottle",
    "bus", "car", "cat", "chair", "cow", "diningtable", "dog",
    "horse", "motorbike", "person", "pottedplant", "sheep", "sofa",
    "train", "tvmonitor",
]


def load_object_detector():
    model_dir = Path(os.getenv("OBJECT_MODEL_DIR", "models"))
    config = model_dir / "MobileNetSSD_deploy.prototxt"
    weights = model_dir / "mobilenet_iter_73000.caffemodel"
    if not config.is_file() or not weights.is_file():
        return None
    try:
        return cv2.dnn.readNetFromCaffe(str(config), str(weights))
    except cv2.error:
        return None


def detect_objects(image, detector, confidence_threshold=0.45):
    if detector is None:
        raise RuntimeError("Object detection model is not installed")
    height, width = image.shape[:2]
    blob = cv2.dnn.blobFromImage(
        cv2.resize(image, (300, 300)),
        scalefactor=0.007843,
        size=(300, 300),
        mean=127.5,
    )
    detector.setInput(blob)
    output = detector.forward()
    detections = []
    for index in range(output.shape[2]):
        confidence = float(output[0, 0, index, 2])
        class_id = int(output[0, 0, index, 1])
        if confidence < confidence_threshold or class_id <= 0 or class_id >= len(LABELS):
            continue
        left, top, right, bottom = output[0, 0, index, 3:7]
        x1 = max(0, min(width, int(float(left) * width)))
        y1 = max(0, min(height, int(float(top) * height)))
        x2 = max(0, min(width, int(float(right) * width)))
        y2 = max(0, min(height, int(float(bottom) * height)))
        if x2 <= x1 or y2 <= y1:
            continue
        detections.append({
            "label": LABELS[class_id],
            "confidence": round(confidence, 4),
            "box": {
                "top_row": round(y1 / height, 6),
                "left_col": round(x1 / width, 6),
                "bottom_row": round(y2 / height, 6),
                "right_col": round(x2 / width, 6),
            },
        })
    return detections
