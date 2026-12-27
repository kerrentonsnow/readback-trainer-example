"""Speech service: audio to text, and text to audio.

It knows nothing about ATC rules or the database. That keeps it easy to replace.
Models run on this machine, so recordings never leave it.
"""

import io
import logging
import os
import time
import wave
from functools import lru_cache
from pathlib import Path

import numpy as np
from fastapi import FastAPI, HTTPException, Request, Response
from pydantic import BaseModel, Field

logging.basicConfig(level=logging.INFO, format="%(message)s")
log = logging.getLogger("speech")
MODELS = Path(os.getenv("MODELS_DIR", "/models"))
app = FastAPI(title="speech")


@lru_cache
def recognizer():
    import sherpa_onnx

    d = MODELS / "sherpa-onnx-whisper-base.en"
    return sherpa_onnx.OfflineRecognizer.from_whisper(
        encoder=str(d / "base.en-encoder.int8.onnx"),
        decoder=str(d / "base.en-decoder.int8.onnx"),
        tokens=str(d / "base.en-tokens.txt"),
        num_threads=2,
    )


@lru_cache
def voice():
    import sherpa_onnx

    d = MODELS / "vits-piper-en_US-lessac-medium"
    vits = sherpa_onnx.OfflineTtsVitsModelConfig(
        model=str(d / "en_US-lessac-medium.onnx"),
        tokens=str(d / "tokens.txt"),
        data_dir=str(d / "espeak-ng-data"),
    )
    model = sherpa_onnx.OfflineTtsModelConfig(vits=vits, num_threads=2)
    return sherpa_onnx.OfflineTts(sherpa_onnx.OfflineTtsConfig(model=model))


def read_wav(data: bytes) -> tuple[np.ndarray, int]:
    """Decode 16 bit mono WAV into samples between -1 and 1."""
    with wave.open(io.BytesIO(data)) as w:
        if w.getsampwidth() != 2 or w.getnchannels() != 1:
            raise ValueError("expected 16 bit mono WAV")
        samples = np.frombuffer(w.readframes(w.getnframes()), dtype=np.int16)
        return samples.astype(np.float32) / 32768, w.getframerate()


def write_wav(samples: np.ndarray, rate: int) -> bytes:
    out = io.BytesIO()
    with wave.open(out, "wb") as w:
        w.setnchannels(1)
        w.setsampwidth(2)
        w.setframerate(rate)
        w.writeframes((np.clip(samples, -1, 1) * 32767).astype(np.int16).tobytes())
    return out.getvalue()


def radio_effect(samples: np.ndarray, rate: int) -> np.ndarray:
    """Keep 300 to 3400 Hz, the narrow band that makes a voice sound like a radio."""
    spectrum = np.fft.rfft(samples)
    freq = np.fft.rfftfreq(len(samples), 1 / rate)
    spectrum[(freq < 300) | (freq > 3400)] = 0
    out = np.fft.irfft(spectrum, len(samples))
    return out / max(float(np.abs(out).max()), 1e-6) * 0.8


class SynthesizeIn(BaseModel):
    text: str = Field(min_length=1, max_length=500)


@app.get("/healthz")
def healthz():
    return {"status": "ok"}


@app.post("/transcribe")
async def transcribe(request: Request):
    start = time.perf_counter()
    try:
        samples, rate = read_wav(await request.body())
    except (ValueError, EOFError, wave.Error) as e:
        raise HTTPException(400, f"bad audio: {e}") from e
    stream = recognizer().create_stream()
    stream.accept_waveform(rate, samples)
    recognizer().decode_stream(stream)
    log.info(
        "transcribed request_id=%s audio_s=%.1f took_s=%.2f",
        request.headers.get("x-request-id"),
        len(samples) / rate,
        time.perf_counter() - start,
    )
    return {"text": stream.result.text.strip()}


@app.post("/synthesize")
def synthesize(body: SynthesizeIn):
    audio = voice().generate(body.text, sid=0, speed=1.1)
    samples = np.asarray(audio.samples, dtype=np.float32)
    wav = write_wav(radio_effect(samples, audio.sample_rate), audio.sample_rate)
    return Response(wav, media_type="audio/wav")
