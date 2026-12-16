#!/usr/bin/env bash
# Rewrites the Go files with gofmt, then with golangci-lint fmt when it is installed.
set -euo pipefail
cd "$(dirname "$0")/.."

gofmt -w .
if command -v golangci-lint >/dev/null 2>&1; then
  golangci-lint fmt
fi
