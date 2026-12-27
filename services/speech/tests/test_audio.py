"""Fast tests for our own audio code. They do not load the speech models."""

import numpy as np
import pytest
from fastapi.testclient import TestClient

from app import app, radio_effect, read_wav, write_wav


def tone(hz, rate=16000):
    return np.sin(2 * np.pi * hz * np.arange(rate) / rate) * 0.5


def test_wav_round_trip():
    samples, rate = read_wav(write_wav(tone(440), 16000))
    assert rate == 16000
    assert np.allclose(samples, tone(440), atol=1e-3)


@pytest.mark.parametrize("hz,kept", [(100, False), (1000, True), (6000, False)])
def test_radio_effect_keeps_only_the_radio_band(hz, kept):
    mixed = tone(hz) + tone(1500)
    spectrum = np.abs(np.fft.rfft(radio_effect(mixed, 16000)))
    assert (spectrum[hz] > 100) == kept


def test_bad_audio_is_a_client_error():
    r = TestClient(app).post("/transcribe", content=b"not audio")
    assert r.status_code == 400
