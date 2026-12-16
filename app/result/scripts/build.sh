#!/usr/bin/env bash
# Builds the production server into .next/standalone (what the image will run).
set -euo pipefail
cd "$(dirname "$0")/.."

exec npm run build
