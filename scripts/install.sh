#!/usr/bin/env bash
#
# Logbook developer bootstrap for Linux.
#
# Installs missing system/toolchain dependencies, builds the Wails desktop app,
# and launches it. Idempotent: every step is a no-op when already satisfied, so
# re-run after pulling changes to rebuild and relaunch.
#
# Usage:
#   ./scripts/install.sh            # set up, build, run
#   ./scripts/install.sh --no-run   # set up and build only
#   ./scripts/install.sh --clean    # remove build artifacts before building
#   ./scripts/install.sh --help
set -euo pipefail

REPO_ROOT="$(cd "$(dirname "${BASH_SOURCE[0]}")/.." && pwd)"

# Keep in sync with the `go` directive in go.mod.
GO_VERSION="1.26.0"

RUN_APP=1
CLEAN=0

for arg in "$@"; do
  case "${arg}" in
    --no-run) RUN_APP=0 ;;
    --clean) CLEAN=1 ;;
    -h | --help)
      printf 'Usage: %s [--no-run] [--clean]\n' "$(basename "${BASH_SOURCE[0]}")"
      printf '  --no-run  set up and build without launching the app\n'
      printf '  --clean   remove build artifacts before building\n'
      exit 0
      ;;
    *)
      printf 'Unknown argument: %s\n' "${arg}" >&2
      printf 'Try: %s --help\n' "$(basename "${BASH_SOURCE[0]}")" >&2
      exit 2
      ;;
  esac
done

log() { printf '==> %s\n' "$*"; }

system_deps_ready() {
  command -v pkg-config >/dev/null 2>&1 || return 1
  pkg-config --exists gtk+-3.0 2>/dev/null || return 1
  # Ubuntu 24.04+ ships WebKit2GTK 4.1; older targets still ship 4.0.
  pkg-config --exists webkit2gtk-4.1 2>/dev/null ||
    pkg-config --exists webkit2gtk-4.0 2>/dev/null
}

install_system_deps() {
  log "Installing GTK3 + WebKit2GTK dev packages and the C toolchain"
  if command -v apt-get >/dev/null 2>&1; then
    export DEBIAN_FRONTEND=noninteractive
    sudo apt-get update -qq
    sudo apt-get install -y --no-install-recommends \
      build-essential pkg-config ca-certificates curl \
      libgtk-3-dev libwebkit2gtk-4.1-dev
  elif command -v dnf >/dev/null 2>&1; then
    sudo dnf install -y gcc pkgconf-pkg-config ca-certificates curl \
      gtk3-devel webkit2gtk4.1-devel
  elif command -v pacman >/dev/null 2>&1; then
    sudo pacman -Sy --needed --noconfirm base-devel pkgconf ca-certificates curl \
      gtk3 webkit2gtk-4.1
  else
    printf 'No supported package manager found (apt, dnf, pacman).\n' >&2
    printf 'Install GTK3 and WebKit2GTK 4.1 development packages manually.\n' >&2
    exit 1
  fi
}

ensure_go() {
  local go_bin=""
  if command -v go >/dev/null 2>&1; then
    go_bin="$(command -v go)"
  elif [ -x /usr/local/go/bin/go ]; then
    go_bin="/usr/local/go/bin/go"
  fi

  if [ -n "${go_bin}" ]; then
    local current
    current="$("${go_bin}" version | awk '{print $3}')"
    if [ "${current}" = "go${GO_VERSION}" ]; then
      export PATH="$(dirname "${go_bin}"):${PATH}"
      return 0
    fi
  fi

  log "Installing Go ${GO_VERSION}"
  local arch
  arch="$(uname -m)"
  case "${arch}" in
    x86_64 | amd64) arch=amd64 ;;
    aarch64 | arm64) arch=arm64 ;;
    *)
      printf 'Unsupported architecture: %s\n' "${arch}" >&2
      exit 1
      ;;
  esac
  local tarball="go${GO_VERSION}.linux-${arch}.tar.gz"
  curl -fsSL "https://go.dev/dl/${tarball}" -o "/tmp/${tarball}"
  sudo rm -rf /usr/local/go
  sudo tar -C /usr/local -xzf "/tmp/${tarball}"
  rm -f "/tmp/${tarball}"
  sudo ln -sf /usr/local/go/bin/go /usr/local/bin/go
  sudo ln -sf /usr/local/go/bin/gofmt /usr/local/bin/gofmt
  export PATH="/usr/local/go/bin:${PATH}"
}

ensure_node() {
  command -v npm >/dev/null 2>&1 && return 0

  if [ -s "${HOME}/.nvm/nvm.sh" ]; then
    log "Loading Node.js from nvm"
    # shellcheck disable=SC1091
    . "${HOME}/.nvm/nvm.sh"
    nvm use --lts >/dev/null 2>&1 || nvm install --lts >/dev/null 2>&1 || true
  fi

  if ! command -v npm >/dev/null 2>&1; then
    printf 'Node.js 20+ and npm are required but were not found.\n' >&2
    printf 'Install Node.js (https://nodejs.org) or nvm, then re-run.\n' >&2
    exit 1
  fi
}

system_deps_ready || install_system_deps
ensure_go
ensure_node

WAILS_TAGS=()
if pkg-config --exists webkit2gtk-4.1 2>/dev/null; then
  WAILS_TAGS=(-tags webkit2_41)
fi

cd "${REPO_ROOT}"

# main.go embeds all:frontend/dist, so Go tooling needs the directory to exist
# before the first Wails build produces the real assets.
mkdir -p frontend/dist
[ -f frontend/dist/index.html ] || touch frontend/dist/index.html

# Wails decides whether to run npm ci from frontend/package.json.md5 and the
# bare existence of node_modules, so an interrupted install leaves an empty
# directory that it happily reports as "Installing frontend dependencies: Done".
# npm only writes .package-lock.json after a completed install, so treat that as
# the real marker instead of trusting the directory.
if [ ! -f frontend/node_modules/.package-lock.json ]; then
  log "Installing frontend dependencies"
  (cd frontend && npm ci)
fi

log "Downloading Go modules"
go mod download

log "Building Logbook"
BUILD_ARGS=(build -skipbindings -nosyncgomod)
if [ "${CLEAN}" -eq 1 ]; then
  BUILD_ARGS+=(-clean)
fi
BUILD_ARGS+=("${WAILS_TAGS[@]}")
go tool wails "${BUILD_ARGS[@]}"

BINARY="${REPO_ROOT}/build/bin/logbook"
if [ "${RUN_APP}" -eq 1 ]; then
  log "Launching ${BINARY}"
  exec "${BINARY}"
else
  log "Build complete: ${BINARY}"
fi
