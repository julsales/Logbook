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
need "$HOOK" 'cd "\$APPDIR/usr/lib"' "relative WebKit helper directory"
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

VERSION_SCRIPT="$ROOT/scripts/check-release-version.sh"
if [[ ! -x "$VERSION_SCRIPT" ]]; then
  echo "error: $VERSION_SCRIPT must be executable" >&2
  exit 1
fi
PRODUCT="$(python3 - "$ROOT/wails.json" <<'PY'
import json, sys
print(json.load(open(sys.argv[1], encoding="utf-8"))["info"]["productVersion"])
PY
)"
got="$("$VERSION_SCRIPT" "v${PRODUCT}")"
if [[ "$got" != "$PRODUCT" ]]; then
  echo "error: check-release-version.sh v${PRODUCT} printed ${got}" >&2
  FAIL=1
fi
pre="$("$VERSION_SCRIPT" "v${PRODUCT}-rc.1")"
if [[ "$pre" != "${PRODUCT}-rc.1" ]]; then
  echo "error: check-release-version.sh v${PRODUCT}-rc.1 printed ${pre}" >&2
  FAIL=1
fi
for bad in "v9.9.9" "v1" "0.1.0" "v1.2.3.4" "nightly"; do
  if "$VERSION_SCRIPT" "$bad" >/dev/null 2>&1; then
    echo "error: check-release-version.sh accepted ${bad}" >&2
    FAIL=1
  fi
done

if [[ "$FAIL" -ne 0 ]]; then
  exit 1
fi
echo "Linux packaging sources ok"
