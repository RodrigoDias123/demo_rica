#!/usr/bin/env bash
# Starts PostgreSQL with Docker Compose and runs result on http://localhost:8080 with reload.
set -euo pipefail
cd "$(dirname "$0")/.."

# Load .env first so the same values reach Docker Compose and the app.
if [[ -f .env ]]; then
  set -a
  source .env
  set +a
fi

docker compose up -d --wait

exec npx next dev -p "${PORT:-8080}"
