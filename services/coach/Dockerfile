FROM python:3.13-slim AS base
WORKDIR /app
COPY requirements.txt .
RUN pip install --no-cache-dir -r requirements.txt
COPY *.py ./

FROM base AS test
COPY . .
RUN pip install --no-cache-dir -r requirements-dev.txt && ruff check . && pytest -q

FROM base
USER nobody
CMD ["uvicorn", "app:app", "--host", "0.0.0.0", "--port", "8000"]
