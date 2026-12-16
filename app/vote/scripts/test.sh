#!/usr/bin/env bash
# Runs the unit tests with coverage; fails under 80%. Extra arguments go to pytest.
set -euo pipefail
cd "$(dirname "$0")/.."

exec .venv/bin/pytest --cov "$@"
