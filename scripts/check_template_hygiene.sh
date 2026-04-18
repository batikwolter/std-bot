#!/usr/bin/env bash
set -euo pipefail

ROOT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")/.." && pwd)"
cd "$ROOT_DIR"

FAILED=0

expect_in_file() {
  local file="$1"
  local pattern="$2"
  local description="$3"
  if rg -n "$pattern" "$file" >/dev/null 2>&1; then
    echo "[OK] $description"
  else
    echo "[FAIL] $description"
    FAILED=1
  fi
}

expect_in_file "AGENTS.md" '^@README\.md$' "AGENTS includes README attachment"
expect_in_file "README.md" 'Bot Platform Template \(Transport-Agnostic\)' "README preserves template identity"

# Keep template repo free from machine-specific absolute paths in tracked docs/workflow files.
out="$(rg -n '/mnt/|/home/' AGENTS.md README.md RTK.md .github/workflows || true)"
if [[ -n "$out" ]]; then
  echo "[FAIL] absolute local paths found in template docs/workflows"
  echo "$out"
  FAILED=1
else
  echo "[OK] no local absolute paths in template docs/workflows"
fi

if [[ "$FAILED" -ne 0 ]]; then
  echo "Template hygiene checks failed."
  exit 1
fi

echo "Template hygiene checks passed."
