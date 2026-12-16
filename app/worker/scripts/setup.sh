#!/usr/bin/env bash
# Downloads the exact module versions pinned in go.mod and go.sum.
set -euo pipefail
cd "$(dirname "$0")/.."

go mod download
