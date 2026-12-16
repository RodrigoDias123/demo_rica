#!/usr/bin/env bash
# Installs the exact dependency versions from package-lock.json.
set -euo pipefail
cd "$(dirname "$0")/.."

npm ci
