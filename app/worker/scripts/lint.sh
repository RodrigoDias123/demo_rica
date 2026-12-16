#!/usr/bin/env bash
# Checks formatting and lint rules with golangci-lint, or gofmt -l and go vet without it. Changes nothing.
set -euo pipefail
cd "$(dirname "$0")/.."

if command -v golangci-lint >/dev/null 2>&1; then
  golangci-lint run "$@"
  exit 0
fi

echo "golangci-lint not found, running gofmt -l and go vet instead" >&2
unformatted="$(gofmt -l .)"
if [[ -n "$unformatted" ]]; then
  echo "These files need gofmt (run scripts/format.sh):" >&2
  echo "$unformatted" >&2
  exit 1
fi
go vet ./...
