#!/usr/bin/env bash
# check-windows-packaging-sources.sh — static checks for the Wails NSIS installer.
set -euo pipefail

ROOT="$(cd "$(dirname "${BASH_SOURCE[0]}")/.." && pwd)"
NSI="$ROOT/build/windows/installer/project.nsi"
INFO="$ROOT/build/windows/info.json"
WAILS="$ROOT/wails.json"
FAIL=0

need() {
  local file="$1" pattern="$2" label="$3"
  if ! grep -Eq "$pattern" "$file"; then
    echo "error: $label: $file does not match $pattern" >&2
    FAIL=1
  fi
}

if [[ ! -f "$NSI" ]]; then
  echo "error: missing $NSI" >&2
  exit 1
fi
if [[ ! -f "$INFO" ]]; then
  echo "error: missing $INFO" >&2
  exit 1
fi

need "$NSI" 'installer\.exe' "NSIS outfile"
need "$NSI" 'wails.webview2runtime' "WebView2 bootstrap"
need "$NSI" 'wails.files' "NSIS file install"
need "$INFO" 'ProductVersion' "Windows version resource"
need "$WAILS" '"productVersion"' "wails productVersion"

if [[ "$FAIL" -ne 0 ]]; then
  exit 1
fi
echo "Windows packaging sources ok"
