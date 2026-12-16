#!/usr/bin/env bash
# Regenerates requirements.txt and requirements-dev.txt from pyproject.toml. Needs uv.
set -euo pipefail
cd "$(dirname "$0")/.."

uv pip compile pyproject.toml --universal --python-version 3.12 --upgrade --quiet -o requirements.txt
uv pip compile pyproject.toml --extra dev --universal --python-version 3.12 --upgrade --quiet -o requirements-dev.txt
echo "requirements.txt and requirements-dev.txt updated"
