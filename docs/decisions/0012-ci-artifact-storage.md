# 0012. CI artifact storage

- Status: Accepted
- Date: 2026-10-20

## Context

Migrated from `CONTEXT.md` on 2026-11-16, when decisions moved to ADRs ([0027](0027-record-decisions-as-adrs.md)). The original wording and its history are in the git history of `CONTEXT.md`.

## Decision

- Pull requests keep packaging and smoke tests. Windows PR installers and AppImage PR uploads expire after one day, allowing manual installation and downstream distro smoke tests. PRs do not upload the standalone Windows executable.
- New pushes cancel superseded CI runs for the same PR. Closing or merging a PR triggers cleanup of its CI artifacts, without deleting release assets or artifacts belonging to open PRs.
- Version-tag releases retain their packaging uploads and publication flow.
