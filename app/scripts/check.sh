#!/usr/bin/env bash
# Runs scripts/lint.sh and scripts/test.sh in every service. Run each service's scripts/setup.sh first.
set -euo pipefail
cd "$(dirname "$0")/.."

failed=()
for service in vote result worker seed; do
  echo "=== ${service}"
  if ! (cd "${service}" && scripts/lint.sh && scripts/test.sh); then
    failed+=("${service}")
  fi
done

if (( ${#failed[@]} > 0 )); then
  echo "Failed: ${failed[*]}" >&2
  exit 1
fi
echo "All services passed lint and tests."
