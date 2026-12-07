from dataclasses import dataclass

import cv2
import numpy as np

MAX_IMAGE_BYTES = 10 * 1024 * 1024
MAX_IMAGE_PIXELS = 25_000_000
MIN_IMAGE_SIDE = 32
ALLOWED_CONTENT_TYPES = {"image/jpeg", "image/png", "image/webp"}


@dataclass(frozen=True)
class DecodedImage:
    image: np.ndarray
    width: int
    height: int


def decode_image(raw: bytes, content_type: str) -> DecodedImage:
    if content_type not in ALLOWED_CONTENT_TYPES:
        raise ValueError("Upload a JPG, PNG or WebP image")
    if not raw:
        raise ValueError("Image file is empty")
    if len(raw) > MAX_IMAGE_BYTES:
        raise ValueError("Image exceeds 10 MB")
    image = cv2.imdecode(np.frombuffer(raw, dtype=np.uint8), cv2.IMREAD_COLOR)
    if image is None:
        raise ValueError("The uploaded file is not a supported image")
    height, width = image.shape[:2]
    if width < MIN_IMAGE_SIDE or height < MIN_IMAGE_SIDE or width * height > MAX_IMAGE_PIXELS:
        raise ValueError("Image dimensions outside supported limits")
    return DecodedImage(image=image, width=width, height=height)
