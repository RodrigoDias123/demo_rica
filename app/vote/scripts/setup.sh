#!/usr/bin/env bash
# Creates .venv and installs the pinned runtime and development dependencies.
set -euo pipefail
cd "$(dirname "$0")/.."

python3 -m venv .venv
.venv/bin/pip install --quiet --upgrade pip
.venv/bin/pip install --quiet -r requirements-dev.txt
echo "Dependencies installed in .venv"
