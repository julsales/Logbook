# 0023. Classifier embedded in the build

- Status: Superseded by [0025](0025-ml-features-are-downloadable-predictive-models.md)
- Date: 2026-11-10

## Context

Migrated from `CONTEXT.md` on 2026-11-16, when decisions moved to ADRs ([0027](0027-record-decisions-as-adrs.md)). The original wording and its history are in the git history of `CONTEXT.md`.

## Decision

- The trained classifier is embedded in the app build (`internal/ml/validity/model`, #149).
