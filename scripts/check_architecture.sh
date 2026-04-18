#!/usr/bin/env bash
set -euo pipefail

ROOT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")/.." && pwd)"
cd "$ROOT_DIR"

MODULE_PATH="$(go list -m -f '{{.Path}}')"
FAILED=0

search_go() {
  local pattern="$1"
  shift
  local targets=("$@")

  if command -v rg >/dev/null 2>&1; then
    rg -n --glob '*.go' "$pattern" "${targets[@]}" || true
  else
    grep -RInE --include='*.go' "$pattern" "${targets[@]}" || true
  fi
}

check_no_match() {
  local description="$1"
  local pattern="$2"
  shift 2

  local out
  out="$(search_go "$pattern" "$@")"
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
  "\"${MODULE_PATH}/internal/(app|adapters|platform)" \
  internal/core

check_no_match \
  "app must not import adapters" \
  "\"${MODULE_PATH}/internal/adapters/" \
  internal/app

check_no_match \
  "transport must not import app/adapters/platform" \
  "\"${MODULE_PATH}/internal/(app|adapters|platform)" \
  internal/transport

# Allow gowa package itself to use dto; forbid dto import from outside the adapter package.
out="$(search_go "\"${MODULE_PATH}/internal/adapters/secondary/messaging/whatsapp/gowa/dto" internal cmd test | grep -v '^internal/adapters/secondary/messaging/whatsapp/gowa/' || true)"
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
