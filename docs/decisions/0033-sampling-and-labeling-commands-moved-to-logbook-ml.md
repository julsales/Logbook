# 0033. Sampling and labeling commands moved to Logbook-ML

- Status: Accepted
- Date: 2026-11-24

## Context

[0032](0032-the-training-dataset-is-generated-in-logbook-ml.md) moved the batch generation of the training dataset to Logbook-ML but left the commands around it here: `derive-sample`, `derive-report`, `label-export`, `label-agreement` and `label-merge`. They work on the dataset, not on app behavior, and Julia asked on 2026-11-24 for them to live in Logbook-ML too.

## Decision

- `derive-sample`, `derive-report`, `label-export`, `label-agreement` and `label-merge` are removed from `cmd/logbook-ml`, with `labeling.BuildItems`, the sheet reader and writer, the kappa code and `labeling.Merge`, and `derived.BuildSplits`. Their replacements are Logbook-ML `src/geracao/amostra.py`, `geracao.py relatorio` and `rotulagem.py` ([its ADR 0014](https://github.com/Logbook-Team/Logbook-ML/blob/main/docs/decisions/0014-labeling-and-sampling-commands-live-here.md)). File formats are unchanged.
- `classify-features` stays here, because it must compute the features with the app's own `validity.PairFeatures` and embedder. `bench` stays, and keeps `derived.StratifiedSample` and `derived.Summarize`. The package `internal/ml/labeling` keeps only the `Item` and `Labelled` records that `classify-features` reads.

## Consequences

- This repository no longer writes or reads annotation sheets; it only reads `labelled.jsonl`.
- Old sheets and `items.jsonl` files made by the Go commands work with the Python ones, and the other way around.
