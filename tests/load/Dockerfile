FROM python:3.11.11-slim-bookworm@sha256:081075da77b2b55c23c088251026fb69a7b2bf92471e491ff5fd75c192fd38e5

ENV PIP_DISABLE_PIP_VERSION_CHECK=1 \
    PYTHONDONTWRITEBYTECODE=1 \
    PYTHONUNBUFFERED=1

WORKDIR /app

RUN groupadd --system --gid 10001 fleetos \
    && useradd --system --uid 10001 --gid fleetos --home-dir /app fleetos

COPY pyproject.toml ./
COPY robot/src ./robot/src
COPY gen/python ./gen/python
COPY tests/load ./tests/load

RUN python -m pip install --no-cache-dir ".[load]"

USER 10001:10001

ENTRYPOINT ["locust"]
