#!/usr/bin/env bash
# check-linux-appimage-distro.sh — run inside a distro container against a built AppImage.
set -euo pipefail

APPIMAGE="${1:-}"
if [[ -z "$APPIMAGE" || ! -f "$APPIMAGE" ]]; then
  echo "usage: check-linux-appimage-distro.sh /path/to/Logbook-x86_64.AppImage" >&2
  exit 1
fi

echo "distro: $(. /etc/os-release 2>/dev/null && echo "${NAME:-unknown} ${VERSION_ID:-}")"
if [[ ! -x "$APPIMAGE" ]]; then
  runnable="$(mktemp /tmp/Logbook-XXXXXX.AppImage)"
  cp "$APPIMAGE" "$runnable"
  chmod +x "$runnable"
  APPIMAGE="$runnable"
fi
export APPIMAGE_EXTRACT_AND_RUN=1
export LOGBOOK_PACKAGING_SMOKE=1
output="$("$APPIMAGE")"
echo "$output"
echo "$output" | grep -q 'logbook packaging smoke ok'
echo "distro AppImage smoke ok"
