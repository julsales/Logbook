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

## RF03 — Labelling and agreement

```bash
# 1. Blind sheets (one per annotator; no model, split, or area columns; rows shuffled). Add -pilot 60 for a pilot round:
#    60 items drawn at random with the seed, the same ones in every annotator's pilot sheet.
go run ./cmd/logbook-ml label-export -annotators a,b

# 2. Each annotator fills the four 0/1 criteria in their sheet (sim/não also accepted)
#    consistente_gabarito, mesmo_conteudo, independente, resposta_unica

# 3. Agreement on questao_valida and per criterion (target κ ≥ 0.60; works on partly filled sheets).
#    Kappa is undefined when chance agreement is 1 (for example, both raters use only one constant label);
#    the report prints null/undefined and does not meet the target in that case.
go run ./cmd/logbook-ml label-agreement -a ml-experiments/labeling/sheet-a.csv -b ml-experiments/labeling/sheet-b.csv

# 4. Final dataset; disagreements go to disagreements.csv to adjudicate, then pass it back
go run ./cmd/logbook-ml label-merge -a ...sheet-a.csv -b ...sheet-b.csv -adjudication ml-experiments/labeling/disagreements.csv
```

`questao_valida` is 1 only when all four criteria are 1. The merged dataset (`ml-experiments/labelled.jsonl`) keeps split, area, model, and base id for the classifier, and marks every row synthetic because the questions are LLM-generated even though the labels are human.
