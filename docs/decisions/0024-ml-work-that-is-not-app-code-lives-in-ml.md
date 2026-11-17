# 0024. ML work that is not app code lives in ml/

- Status: Superseded by [0026](0026-ml-training-lives-in-logbook-ml-the-app-runs-the-models.md)
- Date: 2026-11-10

## Context

Migrated from `CONTEXT.md` on 2026-11-16, when decisions moved to ADRs ([0027](0027-record-decisions-as-adrs.md)). The original wording and its history are in the git history of `CONTEXT.md`.

## Decision

- Everything about the ML track that is not app code (training, MLflow, dashboard, data, docs, the offline CLI) lives in the `ml/` folder of this repository.
