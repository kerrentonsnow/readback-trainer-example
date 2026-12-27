from fastapi.testclient import TestClient

import feedback
from app import app

BODY = {
    "clearance": "climb and maintain five thousand",
    "transcript": "climbing three thousand",
    "elements": [{"label": "Altitude", "accept": ["5000"], "critical": True}],
}


def test_works_without_a_key(monkeypatch):
    monkeypatch.delenv("ANTHROPIC_API_KEY", raising=False)
    r = TestClient(app).post("/evaluate", json=BODY).json()
    assert r["source"] == "rules"
    assert "altitude" in r["feedback"]


def test_ai_outage_falls_back_to_rules(monkeypatch):
    def boom(*_):
        raise TimeoutError

    monkeypatch.setenv("ANTHROPIC_API_KEY", "test")
    monkeypatch.setattr(feedback, "ai_feedback", boom)
    r = TestClient(app).post("/evaluate", json=BODY).json()
    assert r["source"] == "rules"


def test_ai_text_cannot_change_the_score(monkeypatch):
    monkeypatch.setenv("ANTHROPIC_API_KEY", "test")
    monkeypatch.setattr(feedback, "ai_feedback", lambda *_: "Perfect! 100 percent!")
    r = TestClient(app).post("/evaluate", json=BODY).json()
    assert r["source"] == "ai"
    assert r["passed"] is False
    assert r["score"] == 0
