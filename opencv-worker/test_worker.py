import cv2
import numpy as np
import pytest

from analyzers.image import decode_image
from analyzers.quality import inspect_quality


def encoded_image(width=96, height=80):
    image = np.full((height, width, 3), 127, dtype=np.uint8)
    ok, encoded = cv2.imencode(".png", image)
    assert ok
    return encoded.tobytes()


def test_decode_png_and_dimensions():
    decoded = decode_image(encoded_image(), "image/png")
    assert decoded.width == 96
    assert decoded.height == 80


def test_reject_unsupported_content_type():
    with pytest.raises(ValueError, match="JPG, PNG or WebP"):
        decode_image(encoded_image(), "image/gif")


def test_reject_empty_image():
    with pytest.raises(ValueError, match="empty"):
        decode_image(b"", "image/png")


def test_reject_invalid_image_bytes():
    with pytest.raises(ValueError, match="not a supported image"):
        decode_image(b"not an image", "image/png")


def test_quality_metrics_are_finite_and_explainable():
    decoded = decode_image(encoded_image(), "image/png")
    quality = inspect_quality(decoded)
    assert quality["method"] == "grayscale-statistics-and-laplacian-variance"
    assert quality["assessment"] in {"looks_usable", "needs_attention"}
    assert isinstance(quality["notes"], list)
    assert all(np.isfinite(quality[key]) for key in ("brightness", "contrast", "sharpness"))
