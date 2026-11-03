# ML track — how to run

RF08 retrieval and human answer evaluation is documented in [`rag/README.md`](rag/README.md): corpus indexing, annotation preparation, `rag-eval`, and `rag-score`.

Operational guide for the offline steps of the ML track. The contract (targets, splits, metrics) is [`specs/features/ml-track.md`](../../specs/features/ml-track.md); the source proposal is [`docs/proposal/Logbook_Revisao_SR1.pdf`](../proposal/Logbook_Revisao_SR1.pdf).

All steps run through `logbook-ml`, which reuses the app's internal packages and the local Ollama runtime. Experiments use their own workspace (`ml-experiments/workspace.sqlite3` by default, ignored by git), never the student's real workspace. Run `go run ./cmd/logbook-ml` to list commands.

## RF01 — ENEM questions and the retrieval submodel

```bash
# 1. Download maritaca-ai/enem (needs internet access to huggingface.co)
python3 scripts/fetch-enem-dataset.py --out ml-experiments/enem

# 2. Import the text-only questions and embed them with the app's embedding model (needs Ollama running)
go run ./cmd/logbook-ml enem-import -dir ml-experiments/enem

# 3. Retrieve the ENEM questions closest to some study content
go run ./cmd/logbook-ml enem-retrieve -query "fotossíntese e respiração celular" -k 8
```

`enem-import` prints the stored count per edition and area; the target is 393 text-only questions across 2022–2024. Records marked `IU` (image understanding), with figures or image placeholders, and screen-reader (`ledor`) duplicates are skipped. Area comes from an explicit `area` field when present, otherwise from the standard ENEM question numbering. Retrieval searches only the 2022–2023 development editions by default; pass `-years 2024` (or another list) to search the test edition explicitly, and `-area natureza` to restrict the area.

## RF02 — Derived questions

```bash
# 1. Draw the base questions: 100 from 2022–2023 (dev) and 48 from 2024 (test), stratified by area
go run ./cmd/logbook-ml derive-sample

# 2. Generate three derived questions per base question with each model (resumable; Ctrl-C keeps progress)
go run ./cmd/logbook-ml derive-generate -models qwen3:4b,qwen3:1.7b

# 3. Format (≥95%), diversity (≥90%), and latency (median ≤30 s) per model
go run ./cmd/logbook-ml derive-report
```

The base question travels to the model as the delimited note document, never inside the instructions. A reply counts as valid format only when it holds exactly three non-empty question/answer pairs (reasoning blocks and code fences are tolerated). A triple is diverse when no two of its questions reach word-set Jaccard 0.8 after case and accent folding. Every generation is marked synthetic, since its content is LLM-generated.
