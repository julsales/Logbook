# ML track docs moved

The ML track's technical documentation now lives in the private repository [`julsales/logbook-ml`](https://github.com/julsales/logbook-ml), together with the ML data, the labelling sheets, the eval results, the metrics dashboard and the Socratic model's training. Clone it inside this repository as `ml-experiments/` (already ignored by git), which is the default path of every `logbook-ml` command:

```bash
git clone https://github.com/julsales/logbook-ml.git ml-experiments
cd ml-experiments && ./install.sh
```

Where each file went:

| Was here | Now in `logbook-ml` |
| --- | --- |
| `docs/ml/README.md` (how to run each step, publishing the models) | `docs/README.md` |
| `docs/ml/plan.md` (plan and the RF06 `Check` contract) | `docs/plan.md` |
| `docs/ml/memory.md` | `docs/memory.md` |
| `docs/ml/sr2-rehearsal.md` | `docs/sr2-rehearsal.md` |
| `docs/ml/rag/README.md` | `docs/rag/README.md` |
| `docs/ml/rag/*-queries.template.jsonl` | `rag/*-queries.template.jsonl` (default of `rag-eval`); a copy stays in `cmd/logbook-ml/testdata/rag/` for the tests |

What stays here: the ML code (`cmd/logbook-ml`, `internal/ml/`), the contract the app is built against (`specs/features/ml-track.md`, `specs/technical/rag-evaluation.md`) and the proposal (`docs/proposal/`).
