#!/usr/bin/env bash
# Idempotent Cloud Agent bootstrap for Logbook (Wails v2 desktop app).
#
# Runs on top of Cursor's default Ubuntu 24.04 base image (which already
# provides Node.js and the computer-use display). It installs the extra
# pieces the default image lacks: the GTK3 + WebKit2GTK 4.1 GUI toolchain,
# the CGO build toolchain, a Go version matching go.mod, and the project
# dependencies. Safe to re-run: every step is a no-op when already satisfied.
set -euo pipefail

REPO_ROOT="$(cd "$(dirname "${BASH_SOURCE[0]}")/.." && pwd)"

# Keep in sync with the `go` directive in go.mod.
GO_VERSION="1.26.0"

echo "==> Installing system packages (GTK3 + WebKit2GTK 4.1, CGO toolchain, headless X)"
export DEBIAN_FRONTEND=noninteractive
sudo apt-get update -qq
# Ubuntu 24.04 ships WebKit2GTK 4.1 (not 4.0); Wails must be built with the
# webkit2_41 tag against these -dev packages.
sudo apt-get install -y --no-install-recommends \
  build-essential \
  pkg-config \
  ca-certificates \
  curl \
  libgtk-3-dev \
  libwebkit2gtk-4.1-dev \
  xvfb

echo "==> Ensuring Go ${GO_VERSION} (go.mod requires go 1.26)"
need_go=1
if [ -x /usr/local/go/bin/go ]; then
  current="$(/usr/local/go/bin/go version | awk '{print $3}')"
  [ "${current}" = "go${GO_VERSION}" ] && need_go=0
fi
if [ "${need_go}" -eq 1 ]; then
  curl -fsSL "https://go.dev/dl/go${GO_VERSION}.linux-amd64.tar.gz" -o /tmp/go.tgz
  sudo rm -rf /usr/local/go
  sudo tar -C /usr/local -xzf /tmp/go.tgz
  rm -f /tmp/go.tgz
fi
# Put Go on PATH for interactive and non-interactive shells (install/start/agent).
sudo ln -sf /usr/local/go/bin/go /usr/local/bin/go
sudo ln -sf /usr/local/go/bin/gofmt /usr/local/bin/gofmt
export PATH="/usr/local/go/bin:${PATH}"

echo "==> Installing frontend dependencies (npm ci)"
( cd "${REPO_ROOT}/frontend" && npm ci )

echo "==> Downloading Go modules"
( cd "${REPO_ROOT}" && go mod download )

# `main.go` embeds `all:frontend/dist`, so plain `go build/test/vet` needs the
# directory to exist before the first Wails build produces the real assets.
echo "==> Stubbing embed target for pre-build Go commands"
mkdir -p "${REPO_ROOT}/frontend/dist"
[ -f "${REPO_ROOT}/frontend/dist/index.html" ] || touch "${REPO_ROOT}/frontend/dist/index.html"

echo "==> Bootstrap complete"
