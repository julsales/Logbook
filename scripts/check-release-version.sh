#!/usr/bin/env bash
# check-release-version.sh — map a git tag to the AppImage release version.
#
# Tags must be vMAJOR.MINOR.PATCH or vMAJOR.MINOR.PATCH-prerelease.
# The MAJOR.MINOR.PATCH part must match wails.json info.productVersion so a
# tagged GitHub Release cannot silently ship a different product version.
set -euo pipefail

ROOT="$(cd "$(dirname "${BASH_SOURCE[0]}")/.." && pwd)"
TAG="${1:-}"
WAILS="${WAILS_JSON:-$ROOT/wails.json}"

usage() {
  echo "usage: check-release-version.sh vMAJOR.MINOR.PATCH[-prerelease]" >&2
  exit 2
}

if [[ -z "$TAG" ]]; then
  usage
fi

if [[ ! "$TAG" =~ ^v[0-9]+\.[0-9]+\.[0-9]+(-[0-9A-Za-z.-]+)?$ ]]; then
  echo "error: tag ${TAG} is not vMAJOR.MINOR.PATCH" >&2
  exit 1
fi

if [[ ! -f "$WAILS" ]]; then
  echo "error: missing ${WAILS}" >&2
  exit 1
fi

VERSION="${TAG#v}"
BASE="${VERSION%%-*}"
PRODUCT="$(python3 - "$WAILS" <<'PY'
import json, sys
path = sys.argv[1]
with open(path, encoding="utf-8") as fh:
    data = json.load(fh)
product = data.get("info", {}).get("productVersion", "")
if not product:
    raise SystemExit("wails.json is missing info.productVersion")
print(product)
PY
)"

if [[ "$PRODUCT" != "$BASE" ]]; then
  echo "error: tag ${TAG} does not match wails.json productVersion ${PRODUCT}" >&2
  echo "bump info.productVersion in wails.json before tagging" >&2
  exit 1
fi

printf '%s\n' "$VERSION"
