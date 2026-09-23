#!/usr/bin/env bash
# smoke-linux-appimage.sh — FUSE-less AppImage start check (no display required).
set -euo pipefail

ROOT="$(cd "$(dirname "${BASH_SOURCE[0]}")/.." && pwd)"
APPIMAGE="${1:-${APPIMAGE_PATH:-$ROOT/build/bin/Logbook-x86_64.AppImage}}"

if [[ ! -f "$APPIMAGE" ]]; then
  echo "error: AppImage not found: $APPIMAGE" >&2
  exit 1
fi

chmod +x "$APPIMAGE"
export APPIMAGE_EXTRACT_AND_RUN=1
export LOGBOOK_PACKAGING_SMOKE=1

output="$(mktemp)"
trap 'rm -f "$output"' EXIT

if ! "$APPIMAGE" >"$output" 2>&1; then
  echo "error: AppImage smoke failed" >&2
  cat "$output" >&2
  exit 1
fi

if ! grep -q 'logbook packaging smoke ok' "$output"; then
  echo "error: AppImage did not print the packaging smoke line" >&2
  cat "$output" >&2
  exit 1
fi

echo "AppImage smoke ok: $APPIMAGE"
