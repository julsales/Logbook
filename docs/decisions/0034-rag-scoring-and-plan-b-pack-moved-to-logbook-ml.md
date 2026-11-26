# 0034. RAG scoring and the plan B pack moved to Logbook-ML

- Status: Accepted
- Date: 2026-11-26

## Context

[0026](0026-ml-training-lives-in-logbook-ml-the-app-runs-the-models.md) and [0033](0033-sampling-and-labeling-commands-moved-to-logbook-ml.md) set the rule: code that runs in the app, or needs the app's code, stays here; code that only reads result files belongs in Logbook-ML. An audit of `cmd/logbook-ml` on 2026-11-26 found two commands that only read files Logbook-ML writes, and one helper nobody uses.

## Decision

- `rag-score` is removed, with `rageval.ScoreHuman`, `rageval.HumanReport` and the sheet readers. It only read `run.json` and the two human sheets and wrote `rag-report.json`. Its replacement is Logbook-ML `src/rag/pontuar.py`, checked byte for byte against a fixture written by the Go command. `rag-eval` stays: it needs the app's retrievers and chat service, and it still writes `run.json` and the blank sheets (`rageval.JudgmentTemplate`). The run fingerprint is still computed here (`ragEvalRun.fingerprint`) and recomputed there.
- `planb-pack` is removed. It only read the base questions and generations Logbook-ML writes. Its replacement is `src/geracao/geracao.py planb`, and the pack is generated there with the local `qwen3:1.7b` (`geracao.py gerar --url`).
- `enem-retrieve` is removed. It was a debugging helper that no part of the app or of the evaluations used.
- `.gitignore` drops the transition entries for the old `ml/` and `ml-experiments/` folders. `scripts/eval-study-tools/results/study-tool-eval.json` is no longer versioned, following the rule that experiment evidence stays out of git ([0017](0017-rag-evaluation.md)); the readable `study-tool-eval.md` stays, because it decides which AI models stay in the app.

## Consequences

- `cmd/logbook-ml` keeps `enem-import`, `classify-features`, `enem-model-pack`, `rag-index`, `rag-eval` and `bench`.
- A change to `ragEvalRun` or to the `rag-report.json` format must be made in both repositories. The fixture in Logbook-ML `src/rag/testdata/go-rag-score` is the contract.
