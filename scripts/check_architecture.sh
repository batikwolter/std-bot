#!/usr/bin/env bash
set -euo pipefail

ROOT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")/.." && pwd)"
cd "$ROOT_DIR"

MODULE_PATH="$(go list -m -f '{{.Path}}')"
FAILED=0

check_no_match() {
  local description="$1"
  local glob="$2"
  local regex="$3"

  local out
  out="$(rg -n --glob "$glob" "$regex" || true)"
  if [[ -n "$out" ]]; then
    echo "[FAIL] $description"
    echo "$out"
    FAILED=1
  else
    echo "[OK] $description"
  fi
}

check_no_match \
  "core must not import app/adapters/platform" \
  'internal/core/**/*.go' \
  "\"${MODULE_PATH}/internal/(app|adapters|platform)"

check_no_match \
  "app must not import adapters" \
  'internal/app/**/*.go' \
  "\"${MODULE_PATH}/internal/adapters/"

check_no_match \
  "transport must not import app/adapters/platform" \
  'internal/transport/**/*.go' \
  "\"${MODULE_PATH}/internal/(app|adapters|platform)"

# Allow gowa package itself to use dto; forbid dto import from outside the adapter package.
out="$(rg -n --glob '*.go' "\"${MODULE_PATH}/internal/adapters/secondary/messaging/whatsapp/gowa/dto" internal cmd test | rg -v '^internal/adapters/secondary/messaging/whatsapp/gowa/' || true)"
if [[ -n "$out" ]]; then
  echo "[FAIL] gowa dto must not leak outside gowa adapter"
  echo "$out"
  FAILED=1
else
  echo "[OK] gowa dto boundary"
fi

if [[ "$FAILED" -ne 0 ]]; then
  echo "Architecture checks failed."
  exit 1
fi

echo "Architecture checks passed."
