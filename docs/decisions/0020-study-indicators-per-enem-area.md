# 0020. Study indicators per ENEM area

- Status: Superseded by [0069](0069-study-metrics-are-pages-of-study.md)
- Date: 2026-11-08

## Context

Migrated from `CONTEXT.md` on 2026-11-16, when decisions moved to ADRs ([0027](0027-record-decisions-as-adrs.md)). The original wording and its history are in the git history of `CONTEXT.md`.

## Decision

- The study view carries a small read-only panel: retention, mean FSRS retrievability, and ENEM quiz accuracy per area, plus FSRS log loss versus a constant prediction replayed over the real review log. It is descriptive, computed on demand from existing tables, and marked as real data; it never drives scheduling or quiz adaptation.
