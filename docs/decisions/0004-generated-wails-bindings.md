# 0004. Generated Wails bindings

- Status: Accepted
- Date: 2026-09-15

## Context

Migrated from `CONTEXT.md` on 2026-11-16, when decisions moved to ADRs ([0027](0027-record-decisions-as-adrs.md)). The original wording and its history are in the git history of `CONTEXT.md`.

## Decision

- Generated bindings remain versioned under `frontend/wailsjs/` for frontend builds and typechecking from a clean clone.
- Ordinary local build/install commands skip binding regeneration and `go.mod` syncing. Regenerate bindings explicitly only after exported Wails methods change.
