#!/usr/bin/env bash
# check-linux-glibc.sh — fail if the ELF needs a newer glibc than Ubuntu 22.04 (2.35).
set -euo pipefail

ROOT="$(cd "$(dirname "${BASH_SOURCE[0]}")/.." && pwd)"
TARGET="${1:-${BINARY:-$ROOT/build/bin/logbook}}"
MAX="${MAX_GLIBC:-2.35}"

if [[ ! -f "$TARGET" ]]; then
  echo "error: missing ELF $TARGET" >&2
  exit 1
fi

if ! command -v objdump >/dev/null 2>&1; then
  echo "error: objdump is required (binutils)" >&2
  exit 1
fi

versions="$(objdump -T "$TARGET" 2>/dev/null | sed -n 's/.*GLIBC_\([0-9.]*\).*/\1/p' | sort -u -V)"
if [[ -z "$versions" ]]; then
  echo "warning: no GLIBC_* versions found on $TARGET (static or stripped?)"
  exit 0
fi

highest="$(printf '%s\n' "$versions" | tail -n 1)"
python3 - "$highest" "$MAX" <<'PY'
import sys

def parse(v: str) -> tuple[int, ...]:
    return tuple(int(p) for p in v.split("."))

highest, maximum = sys.argv[1], sys.argv[2]
if parse(highest) > parse(maximum):
    print(f"error: {highest} > allowed glibc {maximum}", file=sys.stderr)
    sys.exit(1)
print(f"glibc symbols ok: highest {highest} (max {maximum})")
PY
