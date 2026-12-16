#!/usr/bin/env bash
# Checks formatting and lint rules with ruff. Changes nothing; scripts/format.sh fixes.
set -euo pipefail
cd "$(dirname "$0")/.."

.venv/bin/ruff format --check .
.venv/bin/ruff check .
