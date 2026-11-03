# ML track — how to run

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

## Local benchmark and demo plan B (LOG-24)

```bash
# 1. On the minimum-hardware machine, with Ollama running and qwen3:1.7b pulled:
#    time three derived questions and a Socratic tutor reply for 10 base questions
go run ./cmd/logbook-ml bench -model qwen3:1.7b -n 10 -out ml-experiments/bench.json

# 2. Generate the plan B derivations (resumable) and keep the valid, diverse ones
go run ./cmd/logbook-ml derive-generate -models qwen3:1.7b
go run ./cmd/logbook-ml planb-pack -n 20 -out ml-experiments/plan-b
```

`bench` records OS, architecture, CPU count, RAM and VRAM next to the timings. The targets are a median of 30 s or less for three derived questions (from `derive-report`) and 10 s or less for a tutor reply. The tutor reply uses the side chat's Socratic instructions, with the base question as the note. Commit the JSON report under `docs/ml/bench/` together with the name of the machine model.

`planb-pack` picks 20 base questions whose `qwen3:1.7b` triple has a valid format and is diverse, stratified by area with a fixed seed. It writes one Markdown note per question: the base question, its alternatives, the answer key, and the three `Q:`/`A:` pairs marked as synthetic. Import the folder through the app's folder picker, and the demo then shows ENEM questions and derived questions without live generation. The rehearsal steps are in [`sr2-rehearsal.md`](sr2-rehearsal.md).
