#!/usr/bin/env bash
set -euo pipefail

ROOT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")/.." && pwd)"
cd "$ROOT_DIR"

FAILED=0
STRICT_TEMPLATE_HYGIENE="${STRICT_TEMPLATE_HYGIENE:-0}"

search_file() {
  local pattern="$1"
  local file="$2"
  if command -v rg >/dev/null 2>&1; then
    rg -n "$pattern" "$file" >/dev/null 2>&1
  else
    grep -nE "$pattern" "$file" >/dev/null 2>&1
  fi
}

search_many() {
  local pattern="$1"
  shift
  if [[ "$#" -eq 0 ]]; then
    return 1
  fi

  if command -v rg >/dev/null 2>&1; then
    rg -n "$pattern" "$@" || true
  else
    grep -RInE "$pattern" "$@" || true
  fi
}

report_check() {
  local ok="$1"
  local description="$2"
  local strict_only="${3:-0}"

  if [[ "$ok" -eq 1 ]]; then
    echo "[OK] $description"
    return
  fi

  if [[ "$strict_only" -eq 1 && "$STRICT_TEMPLATE_HYGIENE" != "1" ]]; then
    echo "[WARN] $description (non-blocking outside strict template mode)"
    return
  fi

  echo "[FAIL] $description"
  FAILED=1
}

if [[ -f "AGENTS.md" ]]; then
  if search_file '^@README\.md$' "AGENTS.md"; then
    report_check 1 "AGENTS includes README attachment" 1
  else
    report_check 0 "AGENTS includes README attachment" 1
  fi
else
  report_check 0 "AGENTS.md exists" 1
fi

if [[ -f "README.md" ]]; then
  if search_file 'Bot Platform Template \(Transport-Agnostic\)' "README.md"; then
    report_check 1 "README preserves template identity" 1
  else
    report_check 0 "README preserves template identity" 1
  fi
else
  report_check 0 "README.md exists" 1
fi

# Keep template repo free from machine-specific absolute paths in tracked docs/workflow files.
scan_targets=()
for path in AGENTS.md README.md RTK.md .github/workflows; do
  if [[ -e "$path" ]]; then
    scan_targets+=("$path")
  fi
done

out="$(search_many '/mnt/|/home/' "${scan_targets[@]}")"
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
