#!/usr/bin/env bash
# Rewrites the files Prettier and ESLint can fix.
set -euo pipefail
cd "$(dirname "$0")/.."

exec npm run format
