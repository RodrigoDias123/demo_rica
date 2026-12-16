#!/usr/bin/env bash
# Starts Redis with Docker Compose and runs vote on http://localhost:8080 with reload.
set -euo pipefail
cd "$(dirname "$0")/.."

if [[ -f .env ]]; then
  set -a
  source .env
  set +a
fi
export REDIS_HOST="${REDIS_HOST:-localhost}"

docker compose up -d --wait
exec .venv/bin/uvicorn vote.main:app --reload --host 0.0.0.0 --port "${PORT:-8080}"
