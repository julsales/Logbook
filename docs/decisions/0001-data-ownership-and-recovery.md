# 0001. Data ownership and recovery

- Status: Accepted
- Date: 2026-09-15

## Context

Migrated from `CONTEXT.md` on 2026-11-16, when decisions moved to ADRs ([0027](0027-record-decisions-as-adrs.md)). The original wording and its history are in the git history of `CONTEXT.md`.

## Decision

- Markdown files are authoritative for user-authored note body content; SQLite is authoritative for app-managed state.
- Edit conflicts use last-write-wins with user notification and a recovery snapshot of displaced content.
- User content/history must not be silently deleted or overwritten during reconciliation/recovery.
