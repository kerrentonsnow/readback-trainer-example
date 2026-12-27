"""Coach service: scores a readback with rules, then adds coaching text."""

import logging

from fastapi import FastAPI, Request
from pydantic import BaseModel, Field

from checker import check
from feedback import make_feedback

logging.basicConfig(level=logging.INFO, format="%(message)s")
log = logging.getLogger("coach")
app = FastAPI(title="coach")


class Element(BaseModel):
    label: str
    accept: list[str] = Field(min_length=1)
    critical: bool


class EvaluateIn(BaseModel):
    clearance: str
    transcript: str = Field(max_length=2000)
    elements: list[Element] = Field(min_length=1)


@app.get("/healthz")
def healthz():
    return {"status": "ok"}


@app.post("/evaluate")
def evaluate(body: EvaluateIn, request: Request):
    result = check(body.transcript, [e.model_dump() for e in body.elements])
    feedback, source = make_feedback(body.clearance, body.transcript, result)
    log.info(
        "evaluated request_id=%s score=%s source=%s",
        request.headers.get("x-request-id"),
        result["score"],
        source,
    )
    return {**result, "feedback": feedback, "source": source}
