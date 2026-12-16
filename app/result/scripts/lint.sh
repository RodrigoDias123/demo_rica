#!/usr/bin/env bash
# Checks formatting (Prettier), lint rules (ESLint) and types (tsc). Changes nothing.
set -euo pipefail
cd "$(dirname "$0")/.."

npx prettier --check .
npx eslint
exec npx tsc --noEmit
