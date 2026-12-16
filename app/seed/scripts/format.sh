#!/usr/bin/env bash
# Formats the code and applies the lint fixes ruff can make.
set -euo pipefail
cd "$(dirname "$0")/.."

.venv/bin/ruff format .
.venv/bin/ruff check --fix .
