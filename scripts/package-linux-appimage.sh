#!/usr/bin/env bash
# package-linux-appimage.sh — build Logbook as a portable x86_64 AppImage.
#
# Default builder: Ubuntu 22.04 (glibc 2.35) + WebKit2GTK 4.1 so the image
# runs on Ubuntu 22.04/24.04, Debian 12+, Fedora, Arch, openSUSE Tumbleweed,
# Kubuntu, and KDE neon. Building on newer glibc silently drops older distros.
set -euo pipefail

ROOT="$(cd "$(dirname "${BASH_SOURCE[0]}")/.." && pwd)"
cd "$ROOT"

ARCH="$(uname -m)"
if [[ "$ARCH" != "x86_64" && "$ARCH" != "amd64" ]]; then
  echo "error: AppImage packaging is defined for x86_64 (got ${ARCH})" >&2
  exit 1
fi

OUT_DIR="${OUT_DIR:-$ROOT/build/bin}"
APPDIR="${APPDIR:-$ROOT/build/linux/AppDir}"
CACHE="${LINUXDEPLOY_CACHE:-$ROOT/build/linux/.tool-cache}"
APPIMAGE_NAME="${APPIMAGE_NAME:-Logbook-x86_64.AppImage}"
APPIMAGE_PATH="${APPIMAGE_PATH:-$OUT_DIR/$APPIMAGE_NAME}"
BINARY="${BINARY:-$OUT_DIR/logbook}"
SKIP_BUILD="${SKIP_BUILD:-0}"

LINUXDEPLOY_URL="${LINUXDEPLOY_URL:-https://github.com/linuxdeploy/linuxdeploy/releases/download/1-alpha-20251107-1/linuxdeploy-x86_64.AppImage}"
LINUXDEPLOY_GTK_COMMIT="${LINUXDEPLOY_GTK_COMMIT:-7a3fbc31a9e5075073ff8790f26effbac5f84453}"
LINUXDEPLOY_GTK_URL="${LINUXDEPLOY_GTK_URL:-https://raw.githubusercontent.com/linuxdeploy/linuxdeploy-plugin-gtk/${LINUXDEPLOY_GTK_COMMIT}/linuxdeploy-plugin-gtk.sh}"
LINUXDEPLOY_GTK_SHA256="${LINUXDEPLOY_GTK_SHA256:-b0f4cbc684a0103a9651f0955b635eaea0096b3a66c0f5a2c2aa337960375171}"
APPIMAGETOOL_URL="${APPIMAGETOOL_URL:-https://github.com/AppImage/appimagetool/releases/download/1.9.1/appimagetool-x86_64.AppImage}"
TYPE2_RUNTIME_URL="${TYPE2_RUNTIME_URL:-https://github.com/AppImage/type2-runtime/releases/download/20251108/runtime-x86_64}"

mkdir -p "$OUT_DIR" "$CACHE"
export APPIMAGE_EXTRACT_AND_RUN="${APPIMAGE_EXTRACT_AND_RUN:-1}"

run_appimage_tool() {
  local tool="$1"
  shift
  if [[ ! -x "$tool" ]]; then
    echo "error: missing executable $tool" >&2
    exit 1
  fi
  if APPIMAGE_EXTRACT_AND_RUN=1 "$tool" "$@" ; then
    return 0
  fi
  # Some CI images reject nested AppImages even with EXTRACT_AND_RUN.
  local extract_dir="${tool}.extracted"
  if [[ ! -x "$extract_dir/AppRun" ]]; then
    rm -rf "$extract_dir"
    (
      cd "$(dirname "$tool")"
      APPIMAGE_EXTRACT_AND_RUN=1 "$tool" --appimage-extract >/dev/null
      rm -rf "$extract_dir"
      mv squashfs-root "$extract_dir"
    )
  fi
  "$extract_dir/AppRun" "$@"
}

github_curl() {
  local dest="$1"
  local url="$2"
  local headers=()
  local token="${GITHUB_TOKEN:-${GH_TOKEN:-}}"
  if [[ -n "$token" ]]; then
    headers=(-H "Authorization: Bearer ${token}" -H "Accept: application/octet-stream")
  fi
  echo "downloading $(basename "$dest")"
  curl -fL --retry 8 --retry-delay 4 --retry-all-errors "${headers[@]}" -o "${dest}.tmp" "$url"
  mv "${dest}.tmp" "$dest"
}

ensure_tool() {
  local dest="$1"
  local url="$2"
  if [[ -s "$dest" && -x "$dest" ]]; then
    return 0
  fi
  github_curl "$dest" "$url"
  chmod +x "$dest"
}

ensure_pinned_script() {
  local dest="$1"
  local url="$2"
  local want="$3"
  local got=""
  if [[ -s "$dest" ]]; then
    got="$(sha256sum "$dest" | awk '{print $1}')"
    if [[ "$got" == "$want" ]]; then
      chmod +x "$dest"
      return 0
    fi
    rm -f "$dest"
  fi
  github_curl "$dest" "$url"
  got="$(sha256sum "$dest" | awk '{print $1}')"
  if [[ "$got" != "$want" ]]; then
    rm -f "$dest"
    echo "error: checksum mismatch for $(basename "$dest")" >&2
    exit 1
  fi
  chmod +x "$dest"
}

ensure_file() {
  local dest="$1"
  local url="$2"
  if [[ -s "$dest" ]]; then
    return 0
  fi
  github_curl "$dest" "$url"
}

if [[ "$SKIP_BUILD" != "1" ]]; then
  if [[ ! -x "$BINARY" || "${FORCE_BUILD:-0}" == "1" ]]; then
    echo "building logbook (webkit2_41)"
    go tool wails build -tags webkit2_41 -platform linux/amd64
  fi
fi

if [[ ! -x "$BINARY" ]]; then
  echo "error: missing binary $BINARY (build it or set SKIP_BUILD=0)" >&2
  exit 1
fi

rm -rf "$APPDIR"
mkdir -p \
  "$APPDIR/usr/bin" \
  "$APPDIR/usr/share/applications" \
  "$APPDIR/usr/share/icons/hicolor/256x256/apps" \
  "$APPDIR/usr/share/metainfo" \
  "$APPDIR/apprun-hooks"

install -m 0755 "$BINARY" "$APPDIR/usr/bin/logbook"
install -m 0644 "$ROOT/build/linux/logbook.desktop" "$APPDIR/logbook.desktop"
install -m 0644 "$ROOT/build/linux/logbook.desktop" "$APPDIR/usr/share/applications/logbook.desktop"
ICON_SRC="$ROOT/build/linux/logbook.png"
if [[ ! -f "$ICON_SRC" ]]; then
  echo "error: missing $ICON_SRC (256x256 PNG required by linuxdeploy)" >&2
  exit 1
fi
install -m 0644 "$ICON_SRC" "$APPDIR/logbook.png"
install -m 0644 "$ICON_SRC" "$APPDIR/usr/share/icons/hicolor/256x256/apps/logbook.png"
install -m 0644 "$ROOT/build/linux/io.github.julsales.logbook.metainfo.xml" \
  "$APPDIR/usr/share/metainfo/io.github.julsales.logbook.metainfo.xml"
install -m 0644 "$ROOT/build/linux/apprun-hooks/logbook-desktop.sh" \
  "$APPDIR/apprun-hooks/logbook-desktop.sh"

copy_webkit_helpers() {
  local candidates=(
    /usr/lib/x86_64-linux-gnu/webkit2gtk-4.1
    /usr/lib/webkit2gtk-4.1
    /usr/lib64/webkit2gtk-4.1
  )
  local src
  for src in "${candidates[@]}"; do
    if [[ -d "$src" ]]; then
      mkdir -p "$APPDIR/usr/lib/webkit2gtk-4.1"
      cp -a "$src/." "$APPDIR/usr/lib/webkit2gtk-4.1/"
      echo "bundled WebKit helpers from $src"
      return 0
    fi
  done
  echo "error: WebKit2GTK 4.1 helper processes not found (install libwebkit2gtk-4.1-0)" >&2
  return 1
}
copy_webkit_helpers

# Release builds of WebKitGTK ignore WEBKIT_EXEC_PATH: libwebkit2gtk starts
# WebKitWebProcess and the other helpers, and loads the injected bundle,
# from the absolute directory it was compiled with. On a host that has its
# own WebKitGTK, that runs the host's helpers (another WebKit version)
# against the bundled library, and they abort. Rewrite the directory, in
# place and at the same length, to ././…/webkit2gtk-4.1; the AppRun hook
# changes to usr/lib, where the bundled helpers are.
relocate_webkit_helpers() {
  local lib="$APPDIR/usr/lib/libwebkit2gtk-4.1.so.0"
  if [[ ! -f "$lib" ]]; then
    echo "error: $lib missing; cannot point WebKit at the bundled helpers" >&2
    return 1
  fi
  python3 -I - "$lib" <<'PY'
import sys

path = sys.argv[1]
with open(path, "rb") as fh:
    data = fh.read()
prefixes = [b"/usr/lib/x86_64-linux-gnu/", b"/usr/lib64/", b"/usr/lib/"]
for prefix in prefixes:
    old = prefix + b"webkit2gtk-4.1"
    if old in data:
        break
else:
    raise SystemExit("error: no compiled-in webkit2gtk-4.1 helper directory found")
pad = b"./" * (len(prefix) // 2) + b"/" * (len(prefix) % 2)
new = pad + b"webkit2gtk-4.1"
assert len(new) == len(old)
count = data.count(old)
with open(path, "wb") as fh:
    fh.write(data.replace(old, new))
print(f"relocated {count} WebKit helper path(s): {old.decode()} -> {new.decode()}")
PY
}

copy_soname() {
  local so="$1"
  local dest="$APPDIR/usr/lib/$so"
  if [[ -f "$dest" && ! -L "$dest" ]]; then
    return 0
  fi
  rm -f "$dest"
  local path=""
  path="$(ldconfig -p 2>/dev/null | awk -v so="$so" '$1 == so { print $NF; exit }')"
  if [[ -z "$path" ]]; then
    local cand
    for cand in /lib/x86_64-linux-gnu/"$so" /usr/lib/x86_64-linux-gnu/"$so" /usr/lib64/"$so"; do
      if [[ -e "$cand" ]]; then
        path="$cand"
        break
      fi
    done
  fi
  if [[ -z "$path" ]]; then
    echo "warning: $so not found to bundle" >&2
    return 1
  fi
  cp -L "$path" "$dest"
  chmod 0755 "$dest" 2>/dev/null || true
  echo "bundled $path"
}

skip_host_lib() {
  case "$1" in
    linux-vdso.so*|ld-linux-x86-64.so*|libc.so*|libm.so*|libpthread.so*|libdl.so*|librt.so*|libresolv.so*|libcrypt.so*)
      return 0 ;;
    libnvidia*|libcuda.so*|libGL.so*|libEGL.so*|libGLdispatch.so*|libGLX.so*|libOpenGL.so*|libdrm.so*|libgbm.so*)
      return 0 ;;
    # The C++ runtime is backward compatible and every supported host has a
    # newer one than the build baseline. A bundled copy leaks into the host's
    # WebKit helper processes through LD_LIBRARY_PATH (WebKitGTK ignores
    # WEBKIT_EXEC_PATH outside developer builds) and crashes them when the
    # host's ICU needs a newer CXXABI, as on Ubuntu 26.04.
    libstdc++.so*|libgcc_s.so*)
      return 0 ;;
  esac
  return 1
}

# Walk ldd of the binary and bundled libs. linuxdeploy leaves "system" SONAMEs
# to the host; slim distro images do not have a desktop font stack.
bundle_ldd_deps() {
  local round path so dest copied
  mkdir -p "$APPDIR/usr/lib"
  for round in 1 2 3 4 5 6 7 8; do
    copied=0
    while read -r path; do
      [[ -n "$path" && -e "$path" ]] || continue
      so="$(basename "$path")"
      skip_host_lib "$so" && continue
      dest="$APPDIR/usr/lib/$so"
      if [[ -f "$dest" && ! -L "$dest" ]]; then
        continue
      fi
      rm -f "$dest"
      cp -L "$path" "$dest"
      chmod 0755 "$dest" 2>/dev/null || true
      echo "bundled dep $path"
      copied=1
    done < <(
      {
        ldd "$APPDIR/usr/bin/logbook" 2>/dev/null || true
        find "$APPDIR/usr/lib" -maxdepth 2 \( -type f -o -type l \) \( -name '*.so*' -o -name 'WebKit*' \) -print 2>/dev/null |
          while read -r elf; do
            ldd "$elf" 2>/dev/null || true
          done
      } | awk '/=> \// { print $3 }' | sort -u
    )
    [[ "$copied" -eq 0 ]] && break
  done
}

require_bundled() {
  local so
  for so in "$@"; do
    if [[ ! -f "$APPDIR/usr/lib/$so" || -L "$APPDIR/usr/lib/$so" ]]; then
      echo "error: $so must be a regular file in AppDir/usr/lib" >&2
      ls -l "$APPDIR/usr/lib/$so" 2>/dev/null || true
      return 1
    fi
  done
}

verify_loader_finds_bundled_libs() {
  local line so missing=0
  echo "ldd (LD_LIBRARY_PATH=$APPDIR/usr/lib):"
  while IFS= read -r line; do
    echo "  $line"
    case "$line" in
      *"not found"*)
        so="${line%% *}"
        so="${so##*$'\t'}"
        if skip_host_lib "$so"; then
          continue
        fi
        echo "error: $so is not found even with AppDir/usr/lib on LD_LIBRARY_PATH" >&2
        missing=1
        ;;
    esac
  done < <(LD_LIBRARY_PATH="$APPDIR/usr/lib" ldd "$APPDIR/usr/bin/logbook" 2>/dev/null || true)
  if [[ -f "$APPDIR/usr/lib/libharfbuzz.so.0" ]]; then
    if ! LD_LIBRARY_PATH="$APPDIR/usr/lib" ldd "$APPDIR/usr/lib/libharfbuzz.so.0" 2>/dev/null | grep -q 'libgraphite2.so.3 => /'; then
      echo "error: libharfbuzz cannot resolve libgraphite2.so.3 from AppDir" >&2
      LD_LIBRARY_PATH="$APPDIR/usr/lib" ldd "$APPDIR/usr/lib/libharfbuzz.so.0" || true
      missing=1
    fi
  fi
  [[ "$missing" -eq 0 ]]
}

# linuxdeploy treats several font/text libs as "system" and leaves them to the
# host. Slim distro images (and some spin ISOs) do not ship them; copy them
# next to the binary so RUNPATH $ORIGIN/../lib can load them.
copy_font_stack() {
  local so
  mkdir -p "$APPDIR/usr/lib"
  for so in \
    libfreetype.so.6 \
    libfribidi.so.0 \
    libfontconfig.so.1 \
    libharfbuzz.so.0 \
    libpng16.so.16 \
    libbz2.so.1.0 \
    libbz2.so.1 \
    libbrotlidec.so.1 \
    libbrotlicommon.so.1 \
    libgraphite2.so.3 \
    libexpat.so.1
  do
    copy_soname "$so" || true
  done
}

ensure_tool "$CACHE/linuxdeploy-x86_64.AppImage" "$LINUXDEPLOY_URL"
ensure_pinned_script "$CACHE/linuxdeploy-plugin-gtk.sh" "$LINUXDEPLOY_GTK_URL" "$LINUXDEPLOY_GTK_SHA256"
ensure_tool "$CACHE/appimagetool-x86_64.AppImage" "$APPIMAGETOOL_URL"
ensure_file "$CACHE/runtime-x86_64" "$TYPE2_RUNTIME_URL"
ln -sfn "$CACHE/linuxdeploy-plugin-gtk.sh" "$CACHE/linuxdeploy-plugin-gtk"
chmod +x "$CACHE/linuxdeploy-plugin-gtk.sh"

export DEPLOY_GTK_VERSION=3
export LINUXDEPLOY="${CACHE}/linuxdeploy-x86_64.AppImage"
# Host GPU/display stacks must win (NVIDIA proprietary, Mesa, KWin).
EXCLUDE_LIBS=(
  --exclude-library 'libnvidia*'
  --exclude-library 'libcuda.so*'
  --exclude-library 'libGLX_nvidia.so*'
  --exclude-library 'libGLESv2_nvidia.so*'
  --exclude-library 'libEGL_nvidia.so*'
  --exclude-library 'libstdc++.so*'
  --exclude-library 'libgcc_s.so*'
)

# linuxdeploy looks for plugins next to itself and on PATH.
PATH="$CACHE:$PATH"
export PATH

run_appimage_tool "$CACHE/linuxdeploy-x86_64.AppImage" \
  --appdir "$APPDIR" \
  --executable "$APPDIR/usr/bin/logbook" \
  --desktop-file "$APPDIR/logbook.desktop" \
  --icon-file "$APPDIR/logbook.png" \
  --plugin gtk \
  "${EXCLUDE_LIBS[@]}"

if ! grep -q 'apprun-hooks' "$APPDIR/AppRun" 2>/dev/null; then
  echo "warning: linuxdeploy AppRun does not source apprun-hooks; wrapping" >&2
  mv "$APPDIR/AppRun" "$APPDIR/AppRun.wrapped"
  cat > "$APPDIR/AppRun" <<'EOF'
#!/bin/sh
SELF="$(readlink -f "$0")"
HERE="${SELF%/*}"
export APPDIR="${APPDIR:-$HERE}"
if [ -d "$APPDIR/apprun-hooks" ]; then
  for hook in "$APPDIR/apprun-hooks"/*; do
    [ -f "$hook" ] && . "$hook"
  done
fi
exec "$HERE/AppRun.wrapped" "$@"
EOF
  chmod 0755 "$APPDIR/AppRun"
fi

# linuxdeploy-plugin-gtk's hook forces GDK_BACKEND=x11, which runs the app
# through XWayland on Plasma and GNOME Wayland and makes it sluggish
# (worse on NVIDIA, where the dma-buf renderer is already off). Leave the
# backend to the session, as logbook-desktop.sh intends.
unforce_x11_backend() {
  local hook="$APPDIR/apprun-hooks/linuxdeploy-plugin-gtk.sh"
  [[ -f "$hook" ]] || return 0
  sed -i '/^export GDK_BACKEND=x11/d' "$hook"
  if grep -q 'GDK_BACKEND=x11' "$hook"; then
    echo "error: $hook still forces GDK_BACKEND=x11" >&2
    return 1
  fi
}
unforce_x11_backend

# Re-copy helpers after linuxdeploy in case the plugin pruned them.
copy_webkit_helpers
relocate_webkit_helpers
copy_font_stack
bundle_ldd_deps
require_bundled \
  libfreetype.so.6 \
  libfribidi.so.0 \
  libharfbuzz.so.0 \
  libgraphite2.so.3 \
  libfontconfig.so.1
verify_loader_finds_bundled_libs

# See skip_host_lib: the host's C++ runtime must win.
refuse_bundled_host_runtime() {
  local so found=0
  for so in "$APPDIR"/usr/lib/libstdc++.so* "$APPDIR"/usr/lib/libgcc_s.so*; do
    [[ -e "$so" ]] || continue
    echo "error: $so must not be bundled; the host's C++ runtime is used" >&2
    found=1
  done
  [[ "$found" -eq 0 ]]
}
refuse_bundled_host_runtime

VERSION="${VERSION:-$(git -C "$ROOT" describe --tags --always --dirty 2>/dev/null || echo 0.0.0)}"
export VERSION
export ARCH=x86_64

appimage_ok=0
attempt=1
while [[ "$attempt" -le 3 ]]; do
  if run_appimage_tool "$CACHE/appimagetool-x86_64.AppImage" \
    --no-appstream \
    --runtime-file "$CACHE/runtime-x86_64" \
    "$APPDIR" \
    "$APPIMAGE_PATH"
  then
    appimage_ok=1
    break
  fi
  echo "appimagetool failed (attempt ${attempt}/3)" >&2
  attempt=$((attempt + 1))
  sleep $((attempt * 2))
done
if [[ "$appimage_ok" -ne 1 ]]; then
  echo "error: appimagetool failed after retries" >&2
  exit 1
fi

chmod 0755 "$APPIMAGE_PATH"
echo "wrote $APPIMAGE_PATH"
