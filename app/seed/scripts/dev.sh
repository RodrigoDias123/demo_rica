#!/usr/bin/env bash
# Starts the vote stub with Docker Compose, sends votes to it and prints what it counted.
# Extra arguments go to "seed votes", for example: scripts/dev.sh -a 100 -b 50
set -euo pipefail
cd "$(dirname "$0")/.."

if [[ -f .env ]]; then
  set -a
  source .env
  set +a
fi
port="${STUB_PORT:-8080}"

docker compose up -d --wait
.venv/bin/python -m seed votes --url "http://localhost:${port}/" "$@"
echo "The stub counted: $(curl -s "http://localhost:${port}/counts")"
