#!/usr/bin/env bash
# check-linux-packaging-sources.sh — static checks for desktop, AppStream, KDE hooks.
set -euo pipefail

ROOT="$(cd "$(dirname "${BASH_SOURCE[0]}")/.." && pwd)"
DESKTOP="$ROOT/build/linux/logbook.desktop"
METAINFO="$ROOT/build/linux/io.github.julsales.logbook.metainfo.xml"
HOOK="$ROOT/build/linux/apprun-hooks/logbook-desktop.sh"
FAIL=0

need() {
  local file="$1" pattern="$2" label="$3"
  if ! grep -Eq "$pattern" "$file"; then
    echo "error: $label: $file does not match $pattern" >&2
    FAIL=1
  fi
}

need "$DESKTOP" '^Name=Logbook$' "desktop name"
need "$DESKTOP" '^Exec=logbook$' "desktop exec"
need "$DESKTOP" '^Icon=logbook$' "desktop icon"
need "$DESKTOP" '^StartupWMClass=logbook$' "KDE task grouping"
need "$DESKTOP" '^Categories=Office;Education;$' "desktop categories"
need "$DESKTOP" '^X-KDE-StartupNotify=true$' "KDE startup notify"

need "$HOOK" 'GTK_USE_PORTAL=1' "portal default"
need "$HOOK" 'LD_LIBRARY_PATH' "bundled library path"
need "$HOOK" 'WEBKIT_EXEC_PATH' "WebKit helpers"
need "$HOOK" 'WEBKIT_DISABLE_DMABUF_RENDERER' "NVIDIA/KDE dma-buf workaround"
need "$HOOK" 'Do not force GDK_BACKEND=x11' "Wayland-safe KDE note"

ICON="$ROOT/build/linux/logbook.png"
if [[ ! -f "$ICON" ]]; then
  echo "error: missing 256x256 $ICON" >&2
  FAIL=1
elif command -v file >/dev/null 2>&1; then
  if ! file "$ICON" | grep -q '256 x 256'; then
    echo "error: $ICON must be 256x256 for linuxdeploy" >&2
    FAIL=1
  fi
fi

need "$METAINFO" 'KDE Plasma' "AppStream KDE target"
need "$METAINFO" 'xdg-desktop-portal' "AppStream portal"
need "$METAINFO" '<id>io.github.julsales.logbook</id>' "AppStream id"
need "$METAINFO" 'logbook.desktop' "AppStream launchable"

if command -v desktop-file-validate >/dev/null 2>&1; then
  if ! desktop-file-validate "$DESKTOP"; then
    echo "error: desktop-file-validate failed" >&2
    FAIL=1
  fi
else
  echo "skip desktop-file-validate (not installed)"
fi

if command -v appstreamcli >/dev/null 2>&1; then
  as_out="$(appstreamcli validate --no-net "$METAINFO" 2>&1 || true)"
  printf '%s\n' "$as_out"
  if printf '%s\n' "$as_out" | grep -Eq '^E:|failed: errors: [1-9]'; then
    echo "error: appstreamcli validate failed" >&2
    FAIL=1
  fi
elif command -v appstream-util >/dev/null 2>&1; then
  if ! appstream-util validate-relax "$METAINFO"; then
    echo "error: appstream-util validate-relax failed" >&2
    FAIL=1
  fi
else
  echo "skip AppStream validate (appstreamcli not installed)"
fi

if [[ "$FAIL" -ne 0 ]]; then
  exit 1
fi
echo "Linux packaging sources ok"
