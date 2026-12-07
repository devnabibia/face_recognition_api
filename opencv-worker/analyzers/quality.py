import cv2

from .image import DecodedImage


def inspect_quality(decoded: DecodedImage) -> dict:
    gray = cv2.cvtColor(decoded.image, cv2.COLOR_BGR2GRAY)
    brightness = float(cv2.mean(gray)[0])
    contrast = float(cv2.meanStdDev(gray)[1][0][0])
    sharpness = float(cv2.Laplacian(gray, cv2.CV_64F).var())
    notes = []
    if brightness < 55:
        notes.append("Image may be too dark.")
    elif brightness > 210:
        notes.append("Image may be overexposed.")
    if contrast < 25:
        notes.append("Image has low contrast.")
    if sharpness < 50:
        notes.append("Image may be soft or out of focus.")
    return {
        "brightness": round(brightness, 1),
        "contrast": round(contrast, 1),
        "sharpness": round(sharpness, 1),
        "assessment": "needs_attention" if notes else "looks_usable",
        "notes": notes,
        "method": "grayscale-statistics-and-laplacian-variance",
    }
