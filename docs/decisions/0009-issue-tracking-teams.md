# 0009. Issue tracking teams

- Status: Accepted
- Date: 2026-09-29

## Context

Migrated from `CONTEXT.md` on 2026-11-16, when decisions moved to ADRs ([0027](0027-record-decisions-as-adrs.md)). The original wording and its history are in the git history of `CONTEXT.md`.

## Decision

- Linear is the canonical tracker for this repository's issues and PRDs, in the `Engineering` team (`LOG`), the former `Logbook - G5` team renamed; existing `LOG-*` identifiers were preserved.
- Repository work stays attached to the `Logbook` project inside `Engineering`, and the Linear–GitHub issue sync covers `Engineering (LOG)` ↔ `Logbook-Team/Logbook` (moved from `julsales/Logbook` on 2026-11-16).
- The workspace also has a `Design` team for design work that is outside this repository's scope; its conventions are kept in Linear, not in these docs.
- This split uses the workspace's full team allowance on the current Free plan; a third team needs a plan change, and sub-teams need Business or Enterprise.
