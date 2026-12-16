#!/usr/bin/env bash
# Runs the unit tests with coverage and fails under 80%. Extra arguments go to vitest.
set -euo pipefail
cd "$(dirname "$0")/.."

exec npx vitest run --coverage "$@"
