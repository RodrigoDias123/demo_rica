#!/usr/bin/env bash
# Runs the unit tests with the race detector and fails under 80% coverage. Extra arguments go to go test.
set -euo pipefail
cd "$(dirname "$0")/.."

min=80

go test -race -coverprofile=coverage.out "$@" ./...

total="$(go tool cover -func=coverage.out | awk '/^total:/ { sub(/%/, "", $NF); print $NF }')"
echo "Total coverage: ${total}% (minimum ${min}%)"
if awk -v total="$total" -v min="$min" 'BEGIN { exit !(total < min) }'; then
  echo "Coverage is under ${min}%." >&2
  exit 1
fi
