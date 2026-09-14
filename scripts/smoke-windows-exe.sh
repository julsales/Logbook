#!/usr/bin/env bash
# smoke-windows-exe.sh — start the packaged Windows exe without a GUI.
set -euo pipefail

ROOT="$(cd "$(dirname "${BASH_SOURCE[0]}")/.." && pwd)"
EXE="${1:-${WINDOWS_EXE:-$ROOT/build/bin/logbook.exe}}"

if [[ ! -f "$EXE" ]]; then
  echo "error: Windows exe not found: $EXE" >&2
  exit 1
fi

export LOGBOOK_PACKAGING_SMOKE=1
output="$(mktemp)"
trap 'rm -f "$output"' EXIT

if ! "$EXE" >"$output" 2>&1; then
  echo "error: Windows exe smoke failed" >&2
  cat "$output" >&2
  exit 1
fi

if ! grep -q 'logbook packaging smoke ok' "$output"; then
  echo "error: Windows exe did not print the packaging smoke line" >&2
  cat "$output" >&2
  exit 1
fi

echo "Windows exe smoke ok: $EXE"
