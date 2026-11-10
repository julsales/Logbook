# ML track — how to run

RF08 retrieval and human answer evaluation is documented in [`rag/README.md`](rag/README.md): corpus indexing, annotation preparation, `rag-eval`, and `rag-score`.

Operational guide for the offline steps of the ML track. The contract (targets, splits, metrics) is [`specs/features/ml-track.md`](../../specs/features/ml-track.md); the source proposal is [`docs/proposal/Logbook_Revisao_SR1.pdf`](../proposal/Logbook_Revisao_SR1.pdf).

All steps run through `logbook-ml`, which reuses the app's internal packages and the local Ollama runtime. Experiments use their own workspace (`ml-experiments/workspace.sqlite3` by default, ignored by git), never the student's real workspace. Run `go run ./cmd/logbook-ml` to list commands.

## Training, data, eval results and dashboard

A separate private repository, [`julsales/logbook-ml`](https://github.com/julsales/logbook-ml), is where both predictive models are trained from and where their data and results live: derived questions, the annotators' sheets, `labelled.jsonl`, eval reports (with and without each auxiliary model), and a Dockerised metrics dashboard. The Socratic model's QLoRA training is Python code in that repository. The ENEM classifier is still trained by the Go commands here, because the app computes its features with the same code; that repository's `training/enem/train.sh` only calls them. Clone it as `ml-experiments/`, which is the default path of every `logbook-ml` command and is ignored by this repository's git:

```bash
git clone https://github.com/julsales/logbook-ml.git ml-experiments
cd ml-experiments && ./install.sh   # Ollama, models into model/, ENEM dataset into data/enem
```

Commit each step's outputs there, with the Logbook commit used. The experiment workspace, the raw ENEM download, and the RAG evidence bundles stay local (see that repository's `.gitignore`). Trained models are published as Logbook release assets, not committed to either repository.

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

## RF05 + RF07 — ENEM questions in the app

No CLI step. In the desktop app, Settings → Workspace → "Import folder" picks the directory with the `<year>.jsonl` files from `scripts/fetch-enem-dataset.py` and embeds them in the background. In a note's Quiz tab, "Generate from this note" derives questions with the selected chat model; "Questões do ENEM" starts a quiz from them. The Flashcards tab turns chosen pairs into FSRS cards after confirmation. Derived rows live in `enem_derived_questions` (migration 008) with the RF06 verdict columns `p_invalid`, `filter_decision`, `filter_model`; `internal/enemstudy.Filter` is the consumer side of the RF06 contract.

## RF12 — Student indicators

No CLI step. The Study view (sidebar → Study) shows retention, mean FSRS retrievability and ENEM quiz accuracy per area, and the FSRS log loss versus a constant prediction over the real review log, whenever there are no cards due or a session ends. `internal/studystats` computes it from `review_logs`, `review_items`, `flashcards.enem_area` and `quiz_questions.enem_area`.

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

## RF04 — questao_valida classifier

```bash
# 1. Embed each labelled question, its answer, the base stem, and the alternatives into 8 features (needs Ollama)
go run ./cmd/logbook-ml classify-features

# 2. Grouped 5-fold CV on 2022–2023, one test on 2024, report + exported model
go run ./cmd/logbook-ml classify-train
```

The positive class is **invalid**, since the app uses the classifier to discard questions. Features (`internal/validity/features.go`) are embedding similarities of the derived question to the stem, of the answer to the correct and to the closest wrong alternative (and their margin), of the question+answer pair to stem+key, of the question to its own answer, plus log word counts.

Compared families: two baselines (majority-class prior; a one-feature rule on answer-vs-key similarity) and Logistic Regression (L2 grid), KNN (k grid), and Decision Tree (depth grid). Folds group all derived questions of a base question together; `-folds` must be at least 2 and no greater than the number of distinct development base questions. Each learner family keeps its best configuration by mean fold F1; its decision threshold is the best out-of-fold F1 that keeps invalid recall ≥ 0.80. Baselines keep their fixed label semantics: the prior predicts the training majority class at threshold 0.5, and the similarity rule uses its fitted cut without a second recall-driven threshold adjustment. Each family is then refit on all development data and scored **once** on 2024. The exported model (`ml-experiments/validity-model.json`) is the non-baseline family with the best cross-validated F1, never chosen by the test score. Reported: invalid-class F1 (primary), precision, recall, PR-AUC, Brier, whether each model beats both baselines on 2024, and whether recall ≥ 0.80. The threshold is tuned on the same out-of-fold predictions the CV F1 summarizes, so CV F1 is slightly optimistic; the 2024 score is the unbiased one.

## RF06 — Filter in the app

```bash
# Ship the classifier exported by classify-train with the app build
cp ml-experiments/validity-model.json internal/validity/model/validity-model.json
CGO_ENABLED=0 go test ./internal/validity   # refuses a model whose feature list differs from the build
```

`validity.Shipped()` loads the embedded model, and `validity.NewFilter(classifier, embedder).Check(ctx, base, pairs)` returns one verdict per derived pair, in order: `approved` or `rejected` with P(invalid) and the classifier id (`family params`), using the exported `Threshold`. Features come from `validity.PairFeatures`, the same code `classify-features` trains on, with the app's embedding model in one batch per base question. Without a shipped model or with embeddings unavailable, every pair is `unfiltered` and the call still succeeds, so the quiz is never blocked; only context cancellation returns an error. The quiz and flashcard flows (RF05/RF07) store the verdict with each derived question and never use `rejected` ones.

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
