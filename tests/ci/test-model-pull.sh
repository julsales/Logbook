#!/usr/bin/env bash
# test-model-pull.sh — Ollama model-pull tests for Linux and Windows CI.
#
# Hits a loopback httptest Ollama stand-in (POST /api/pull). Does not download
# real weights and does not touch the network beyond 127.0.0.1.
set -euo pipefail

ROOT="$(cd "$(dirname "${BASH_SOURCE[0]}")/../.." && pwd)"
cd "$ROOT"
mkdir -p frontend/dist
if [[ ! -f frontend/dist/index.html ]]; then
  touch frontend/dist/index.html
fi

echo "model pull tests on $(go env GOOS)/$(go env GOARCH) CGO_ENABLED=${CGO_ENABLED:-unset}"

go test ./internal/testing/loopback ./internal/ai \
  -count=1 -timeout 120s \
  -run '^(TestServerListensOn127001|TestPull|TestListInstalled|TestDefaultPull|TestCliPull|TestRemoveModel)'

go test . -count=1 -timeout 120s -run '^TestStartModelPull'

echo "model pull tests ok"
