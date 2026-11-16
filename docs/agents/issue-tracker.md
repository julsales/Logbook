# Issue tracker: Linear

Linear is the canonical tracker for Logbook issues and PRDs, in the `Engineering` team (`LOG`).

- **`Engineering` (`LOG`)** owns repository work: product behavior, bugs, refactors, tooling, and PRDs. It is the team synced with GitHub, and the `Logbook` project holds the current engineering work.
- **`Design` (`DES`)** is a separate team for design work and sits outside this repository's workflow. Its conventions live in Linear, so repository issues should not reference it.

GitHub Issues remains connected to the repository and pull requests through the configured Linear sync (`Engineering (LOG)` ↔ `Logbook-Team/Logbook`); treat synced GitHub issues as the repository-facing counterpart of Linear work, not as a second planning system.

Do not create a separate GitHub Projects board or duplicate unsynced issues. When working from a GitHub issue or pull request, follow its Linear link when available and keep planning/status updates in Linear.

## Conventions

- **Create, triage, or update planned work**: use the `Engineering` team in Linear, and attach the work to the `Logbook` project when it belongs to the product.
- **Design work**: lives in the `Design` team in Linear only. Do not create a GitHub issue for it.
- **Read repository/PR context**: use the linked GitHub issue or PR; GitHub issue numbers remain useful in code references and review discussion.
- **Sync**: rely on the existing Linear–GitHub issue sync for corresponding records. Do not independently create a second issue when a synced record already exists.

The GitHub repository is inferred from `git remote -v`; this clone targets `Logbook-Team/Logbook` (moved from `julsales/Logbook` on 2026-11-16; the old URL redirects).

## Pull requests as a triage surface

**PRs as a request surface: no.**

GitHub shares one number space across issues and pull requests. Resolve an ambiguous `#42` with `gh pr view 42`, falling back to `gh issue view 42`.

## When a skill says "publish to the issue tracker"

Create or update the work item in the Linear team that owns it: `Engineering` for repository work, `Design` for design work.

## When a skill says "fetch the relevant ticket"

Open the linked Linear work item. Use the GitHub issue for repository discussion and pull request context when needed.

## Wayfinding operations

Used by `/wayfinder`. The map is a single Linear issue with child issues as tickets.

- **Map**: a Linear issue labelled `wayfinder:map`, holding Notes, Decisions-so-far, and Fog.
- **Child ticket**: a Linear child issue linked to the map. If child issues are unavailable, use a task list and link each item to the map.
- **Blocking**: use Linear issue dependencies. Fall back to a `Blocked by: <Linear issue link>` line when unavailable.
- **Frontier query**: select the first open, unblocked, unassigned child in map order.
- **Claim**: assign the Linear child issue to the current contributor.
- **Resolve**: comment with the answer, close the ticket, and append its context pointer to the map.
