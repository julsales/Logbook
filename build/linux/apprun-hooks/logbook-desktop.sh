# linuxdeploy-plugin-gtk.sh should already have set APPDIR. EXTRACT_AND_RUN
# and a raw AppDir launch sometimes leave it empty; fall back to AppRun's dir.
if [ -z "${APPDIR:-}" ]; then
  APPDIR="$(CDPATH= cd -- "$(dirname -- "$0")" && pwd)"
  export APPDIR
fi

# Nested GTK/HarfBuzz deps (graphite2, freetype, fribidi) live in usr/lib.
# Their own RUNPATH does not inherit the main ELF's $ORIGIN/../lib, so the
# dynamic loader only sees them when this directory is on LD_LIBRARY_PATH.
if [ -d "$APPDIR/usr/lib" ]; then
  export LD_LIBRARY_PATH="$APPDIR/usr/lib${LD_LIBRARY_PATH:+:$LD_LIBRARY_PATH}"
fi

# Native file pickers on KDE Plasma, GNOME, and other XDG desktops.
# GTK 3.24+ talks to xdg-desktop-portal; Plasma provides
# xdg-desktop-portal-kde. Do not force GDK_BACKEND=x11 — Plasma Wayland
# and GNOME Wayland should keep their session backend.
if [ -z "${GTK_USE_PORTAL+x}" ]; then
  export GTK_USE_PORTAL=1
fi

# Bundled WebKitGTK 4.1 helpers (WebKitWebProcess, WebKitNetworkProcess,
# WebKitGPUProcess). Without WEBKIT_EXEC_PATH they look under /usr/lib
# and fail on distros that only have a different prefix.
if [ -n "${APPDIR:-}" ] && [ -d "$APPDIR/usr/lib/webkit2gtk-4.1" ]; then
  if [ -z "${WEBKIT_EXEC_PATH+x}" ]; then
    export WEBKIT_EXEC_PATH="$APPDIR/usr/lib/webkit2gtk-4.1"
  fi
fi

# NVIDIA + WebKitGTK + Plasma Wayland: the dma-buf renderer often crashes.
# Leave the variable alone when the user already set it.
if [ -z "${WEBKIT_DISABLE_DMABUF_RENDERER+x}" ]; then
  if [ -e /proc/driver/nvidia/version ] || [ -e /dev/nvidia0 ]; then
    export WEBKIT_DISABLE_DMABUF_RENDERER=1
  fi
fi
