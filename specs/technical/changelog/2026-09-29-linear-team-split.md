# 2026-09-29 — Linear teams split into Engineering and Design

The maintainer split the single Linear team `Logbook - G5` into two teams: `Engineering` (`LOG`) for repository work and `Design` (`DES`) for design work. The existing `LOG-*` issues stayed with `Engineering`, so their identifiers and the GitHub issue sync (`Engineering (LOG)` ↔ `julsales/Logbook`) are unchanged.

Design is a separate Linear team for design work and sits outside the repository's workflow: it does not sync with GitHub, and design issues live only in Linear. Its conventions are kept in Linear rather than in the repository docs.

The identifier stayed `LOG` because it already appears in issue links, branch names, and review discussion. Changing it would not rewrite existing identifiers, so it would only introduce a second prefix for future issues.

The workspace runs on the Free plan, whose team allowance is now fully used: the create-team form reports that the limit is reached, so a third team requires a plan change. Nested sub-teams require Business or Enterprise.

`CONTEXT.md` records the current decision, and `docs/agents/issue-tracker.md` defines where each kind of work goes.
