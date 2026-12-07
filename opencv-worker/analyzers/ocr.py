import pytesseract
from pytesseract import Output


def extract_text(image, max_chars=30000):
    data = pytesseract.image_to_data(
        image,
        output_type=Output.DICT,
        config="--oem 3 --psm 6",
        timeout=15,
    )
    words = []
    lines = {}
    for index, raw_text in enumerate(data.get("text", [])):
        value = str(raw_text).strip()
        if not value:
            continue
        try:
            confidence = float(data["conf"][index])
        except (ValueError, TypeError, KeyError):
            continue
        if confidence < 0:
            continue
        word = {
            "text": value[:200],
            "confidence": round(confidence / 100, 3),
            "box": {
                "left": int(data["left"][index]),
                "top": int(data["top"][index]),
                "width": int(data["width"][index]),
                "height": int(data["height"][index]),
            },
        }
        words.append(word)
        line_key = tuple(
            data.get(field, [0] * len(data["text"]))[index]
            for field in ("page_num", "block_num", "par_num", "line_num")
        )
        lines.setdefault(line_key, []).append(value)
    text = "\n".join(" ".join(lines[key]) for key in sorted(lines))[:max_chars]
    return {
        "text": text,
        "word_count": len(words),
        "words": words[:1000],
        "engine": "tesseract",
        "truncated": len(text) >= max_chars or len(words) > 1000,
    }
