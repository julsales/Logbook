# 0032. The training dataset is generated in Logbook-ML

- Status: Accepted
- Date: 2026-11-23

## Context

[0026](0026-ml-training-lives-in-logbook-ml-the-app-runs-the-models.md) kept question generation in this repository, because the app has its own generator. Generating the training dataset is an ML task, though, and Julia decided on 2026-11-23 that it lives in Logbook-ML, built from the prompts and checks the app uses. The app does not use the dataset generator: it only keeps its common runtime generator, which will use the model trained in Logbook-ML.

## Decision

- The batch generation of the training dataset (the staged generator, the external verifier, the calculator for numeric answers and the `derive-generate` and `derive-verify` commands) is removed from this repository. It lives in Logbook-ML `src/geracao/` ([its ADR 0013](https://github.com/Logbook-Team/Logbook-ML/blob/main/docs/decisions/0013-dataset-generation-lives-here-prompts-are-sourced-here.md)), and Logbook-ML is the source of the question-generation prompts.
- This repository keeps the runtime generator (`internal/ml/derived/` `prompt.go`, `generator.go`, `parse.go`) that the app and `bench` use, the types it shares with the files Logbook-ML writes (`Pair`, `Generation`, `Signals`), and the offline commands that read those files (`derive-sample`, `derive-report`, `label-*`, `classify-features`, `bench`).

## Consequences

- The rules of [0031](0031-derived-question-command-and-alternatives-must-agree.md) for the staged generator and the verifier now live in Logbook-ML; the line in the runtime generator prompt stays here.
- The runtime generator can later use the model trained in Logbook-ML, with its own prompt, without changing the dataset generator.
- The existing batches (for example `lote-14b`) are not regenerated.
