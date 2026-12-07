FROM python:3.12-slim
ENV PYTHONDONTWRITEBYTECODE=1 PYTHONUNBUFFERED=1 OBJECT_MODEL_DIR=/app/models
WORKDIR /app
RUN apt-get update && apt-get install -y --no-install-recommends libglib2.0-0 libgomp1 tesseract-ocr curl && rm -rf /var/lib/apt/lists/*
COPY requirements.txt .
RUN pip install --no-cache-dir -r requirements.txt
COPY app.py .
COPY analyzers ./analyzers
RUN mkdir -p /app/models \
 && curl -fL --retry 3 --retry-delay 2 https://raw.githubusercontent.com/chuanqi305/MobileNet-SSD/master/deploy.prototxt -o /app/models/MobileNetSSD_deploy.prototxt \
 && curl -fL --retry 3 --retry-delay 2 https://github.com/chuanqi305/MobileNet-SSD/raw/master/mobilenet_iter_73000.caffemodel -o /app/models/mobilenet_iter_73000.caffemodel
EXPOSE 8090
CMD ["uvicorn","app:app","--host","0.0.0.0","--port","8090"]
