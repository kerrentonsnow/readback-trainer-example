# Download the models once. Checksums prove we got the exact files we tested.
FROM python:3.15-slim AS models
RUN apt-get update && apt-get install -y curl bzip2
WORKDIR /models
RUN curl -fsSL -o w.tar.bz2 https://github.com/k2-fsa/sherpa-onnx/releases/download/asr-models/sherpa-onnx-whisper-base.en.tar.bz2 \
 && echo "475bc7052ce299c007f6d5d5407ba8601f819a2867f6eecee510ed17df581542  w.tar.bz2" | sha256sum -c \
 && tar xjf w.tar.bz2 && rm w.tar.bz2 \
 && rm -rf sherpa-onnx-whisper-base.en/test_wavs sherpa-onnx-whisper-base.en/base.en-encoder.onnx sherpa-onnx-whisper-base.en/base.en-decoder.onnx
RUN curl -fsSL -o p.tar.bz2 https://github.com/k2-fsa/sherpa-onnx/releases/download/tts-models/vits-piper-en_US-lessac-medium.tar.bz2 \
 && echo "9e3febfacf0abf4270172d2958bcec246032b7e88efc2720840cc80c93de334e  p.tar.bz2" | sha256sum -c \
 && tar xjf p.tar.bz2 && rm p.tar.bz2

FROM python:3.15-slim AS base
WORKDIR /app
COPY requirements.txt .
RUN pip install --no-cache-dir -r requirements.txt
COPY app.py .

FROM base AS test
COPY . .
RUN pip install --no-cache-dir -r requirements-dev.txt && ruff check . && pytest -q

FROM base
COPY --from=models /models /models
USER nobody
CMD ["uvicorn", "app:app", "--host", "0.0.0.0", "--port", "8000"]
