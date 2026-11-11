# Logbook — Project Context

This is the living record of **human-confirmed, durable project decisions** and shared terminology. It exists so decisions made in conversation do not disappear when an agent/session changes.

It is intentionally short. Detailed behavior belongs in focused specs linked from `specs/README.md`; implementation history belongs in changelogs and `specs/history/`.

## How agents maintain this file

A durable user decision is one that changes or constrains product behavior, UX, architecture, scope, repository workflow, or shared terminology.

When the user/maintainer makes a durable decision:

1. Record or update the concise current decision here.
2. Reconcile the relevant **focused spec** in the same change.
3. Add a dated changelog entry when preserving rationale/history will help future work.
4. If the decision replaces an older one, move/mark the older entry under **Superseded decisions** with the date and replacement instead of silently deleting it.

Do not add transient debugging hypotheses, exploratory ideas, agent preferences, or implementation details that are already obvious from code/tests. Do not infer a user decision that was never made.

If this file conflicts with an old phase/task document, this file and the current focused specs win. If it conflicts with tested current behavior unexpectedly, surface the inconsistency and reconcile it rather than silently choosing one.

## Current durable decisions

### CI artifact storage — 2026-10-20

- Pull requests keep packaging and smoke tests. Windows PR installers and AppImage PR uploads expire after one day, allowing manual installation and downstream distro smoke tests. PRs do not upload the standalone Windows executable.
- New pushes cancel superseded CI runs for the same PR. Closing or merging a PR triggers cleanup of its CI artifacts, without deleting release assets or artifacts belonging to open PRs.
- Version-tag releases retain their packaging uploads and publication flow.

### RAG evaluation — 2026-10-25

- RF08 evaluates ENEM and general-chat retrieval separately with 40 and 20 human-reviewed relevance queries. Hit@8 uses the first eight eligible results; MRR uses the full eligible production ranking, without the UI result cap.
- Faithfulness, citation support, and answer relevance require two distinct human raters; no LLM judge or fabricated annotations. Query candidates are explicitly synthetic and unreviewed until the team supplies relevance judgments.
- General chat currently exposes turn-level source references. Citation evaluation requires human alignment to verbatim answer sentences; unaligned references are unsupported. Reports name this protocol instead of claiming the app emits inline citations.
- RF08 chunk identities distinguish source files and repeated occurrences, remaining stable when the same source-file inventory is rebuilt with different SQLite ids. Positive reference-support judgments require both a verbatim answer claim and an excerpt of its captured source; this measures support under human alignment, not model-emitted inline citation accuracy.
- Experiment evidence stays in the ignored ML workspace. Aggregate reports omit note bodies, prompts, and generated answers and distinguish real/synthetic/mixed provenance.

### Branch naming — 2026-10-25, widened 2026-11-10

- Branch names and pull request titles must never contain the name of an AI tool or coding agent (`codex`, `claude`, `cursor`, `copilot`, or any similar tool); use descriptive names such as `feat/`, `fix/`, or `docs/`. The 2026-10-25 wording covered only `codex` and is superseded by this one.

### Documentation and agent context — 2026-09-15

- The root `PLAN.md` is retired as an active source of truth. Its Phase 1 hardening snapshot is preserved under `specs/history/phase-1/hardening-plan.md` for regression/debugging context.
- The standalone `wireframe/` implementation is retired. The production React UI is the screen-structure source of truth; `DESIGN.md` owns design tokens/system rules.
- Completed phase/task specs remain available under `specs/history/` because they contain useful original intent, boundaries, tests, and bug-regression context. They are historical reference only, not current requirements.
- Current specs are split into focused domain files and routed through `specs/README.md` so agents load only the context needed for a task.
- Dated changelogs remain part of the repository as decision/rationale history.
- The Matt Pocock engineering-skill setup remains supported through `docs/agents/issue-tracker.md`, `docs/agents/triage-labels.md`, and `docs/agents/domain.md`.
- Agents must keep durable user decisions alive by updating this file and the affected focused spec in the same change.

### Issue tracking — 2026-09-26

- Linear is the canonical place to plan and manage Logbook issues and PRDs. GitHub Issues remains connected for repository and pull request context through the configured sync; do not maintain a separate GitHub Projects planning board or duplicate unsynced issues.
- `docs/agents/issue-tracker.md` defines the operational workflow and sync boundary.

### Issue tracking — teams — 2026-09-29

- Linear is the canonical tracker for this repository's issues and PRDs, in the `Engineering` team (`LOG`), the former `Logbook - G5` team renamed; existing `LOG-*` identifiers were preserved.
- Repository work stays attached to the `Logbook` project inside `Engineering`, and the Linear–GitHub issue sync covers `Engineering (LOG)` ↔ `julsales/Logbook`.
- The workspace also has a `Design` team for design work that is outside this repository's scope; its conventions are kept in Linear, not in these docs.
- This split uses the workspace's full team allowance on the current Free plan; a third team needs a plan change, and sub-teams need Business or Enterprise.

### Engineering workflow and maintainability — 2026-09-19

- Non-trivial behavior changes and testable bug fixes follow strict **RED-GREEN-REFACTOR**. Testable bug fixes include a regression test that fails before the fix and passes after it.
- Production code is organized into focused, cohesive modules/packages by stable domain and responsibility. Avoid god objects, catch-all managers, cyclic dependencies, cross-layer shortcuts, and phase-shaped production code.
- Keep cyclomatic complexity low by refactoring excessive branching and nesting into clearer responsibilities, guard clauses, focused helpers, table-driven dispatch, domain types, or explicit state machines as appropriate.
- There is no arbitrary numeric cyclomatic-complexity limit unless repository tooling later adopts and enforces one; readability and safe testability are the governing constraints.
- Prefer simple, explicit, testable code and narrow boundaries over clever abstractions, speculative interfaces, hidden indirection, or framework-style magic.

### Data ownership and recovery

- Markdown files are authoritative for user-authored note body content; SQLite is authoritative for app-managed state.
- Edit conflicts use last-write-wins with user notification and a recovery snapshot of displaced content.
- User content/history must not be silently deleted or overwritten during reconciliation/recovery.

### Import and PDF scope

- Selectable-text PDF import/export is supported; OCR for image-only PDFs remains expansion scope.
- First-run import may create/restore the default workspace rather than requiring a separate manual setup step.

### Machine Learning track scope (SR1 revision) — 2026-10-20

- The revised proposal `ml/docs/Logbook_Revisao_SR1.pdf` defines the ML scope; its contract lives in `specs/features/ml-track.md`.
- Front A: ENEM questions (`maritaca-ai/enem`, 393 without images) are retrieved by the embedding submodel; a local LLM generates three derived questions per base question; a binary classifier over human `questao_valida` labels filters them before the quiz and flashcards.
- Front B: a Qwen3-1.7B model fine-tuned with QLoRA on role-inverted SocraticChat drives Socratic mode. ~~Falling back to the current instruction when the model is missing~~ (superseded 2026-11-10: Socratic mode exists only once the Socratic model is downloaded, see below).
- The student simulator, mastery estimation, Smart Review custom model, and automatic quiz adaptation are out of scope. FSRS is the learner-performance signal. ~~Bootstrap dataset, Airflow, MQTT, local API, and technical dashboard are out of scope~~ (superseded 2026-11-11, see below).
- Everything about the ML track that is not app code lives in `ml/` (decision of 2026-11-10, replacing the separate `logbook-ml` repository): the `logbook-ml` CLI (`ml/src/logbook-ml`), docs and the SR1 proposal PDF (`ml/docs/`), training (`ml/src/`), MLflow tracking and Model Registry (`ml/src/mlflow/`, `ml/notebooks/`), the metrics dashboard (`ml/app/`) and data and results (`ml/data/`). Rule: Go everywhere, Python only where Go cannot do it (QLoRA training, MLflow, Streamlit). `internal/ml/` stays at the root because the app imports it. The ML dashboard and MLflow are offline tools for reporting the ML-track results to the course; they are not part of the app, so the "technical dashboard" exclusion above (an in-app dashboard) still holds.
- Every reported ML result states whether it comes from real or synthetic data; 2024 ENEM is the single held-out test window.
### Course specification for the ML project — 2026-11-11

- The course published its official ML project specification; it sets what is graded and is summarised, with the gap analysis, in `ml/docs/requisitos.md`. Where it differs from the group's proposal, the course specification wins.
- In scope from now on: an EDA notebook over the bootstrap dataset (ENEM questions plus the labelled derived questions), at least five interpreted visualisations, holdout + k-fold + Leave-One-Out when applicable, documented hyperparameter search, a baseline plus at least three of KNN, Decision Tree, Random Forest, AdaBoost and MLP, separate MLflow experiments, Apache Airflow, an inference API, one Docker Compose that starts everything, a dashboard that reads the API, and the report in the SBC template.
- Derived questions are ENEM format, multiple choice A–E with one key (Julia, 2026-11-11), replacing the question-and-answer pairs of the SR1 proposal. This is a deliberate departure from the proposal; the generation method is still a prototype, and the classifier features will change with it.
- No embedded system and no MQTT (Julia, 2026-11-11): nothing would publish to a broker, and the app speaks HTTP. New data reaches the pipeline through the inference API and is stored in a database. The report justifies this.
- `ml/` follows the course's suggested repository layout (Julia, 2026-11-11): `ml/data/` (was `ml/experiments/`), `ml/notebooks/`, `ml/src/` (training code: `logbook-ml/` CLI, was `ml/cmd/logbook-ml`; `enem/` and `socratic/`, were `ml/training/`; `mlflow/`, was `ml/mlflow/`), `ml/dags/`, `ml/api/`, `ml/app/` (dashboard, was `ml/dashboard/`), `ml/mlruns/` (MLflow store, was `ml/experiments/mlflow/`), `ml/reports/`, `ml/requirements.txt`. Older entries above that name the previous paths are superseded on paths only.

### ML features are downloadable predictive models — 2026-11-10

- The ML track's contribution in the app is **two auxiliary predictive models the user downloads**: the **ENEM model** (questao_valida classifier, RF04/RF06) and the **Socratic model** (Qwen3-1.7B fine-tuned with QLoRA, RF09–RF11). Both are listed in Settings → AI and Chat → "Predictive models", next to the chat models, with the download icon and an "ML" badge.
- The app ships **no dataset** and never downloads a dataset. The ENEM model is one file (`enem-model.json.gz`) holding the classifier and the text-only ENEM questions it checks against; downloading it is what turns on the ENEM features (quiz section, flashcard action, ENEM progress in reviews). Removing it hides them again.
- Downloading the Socratic model is what turns on Socratic mode: without it the Socratic button is disabled and explains where to download it; with it, Socratic turns in note chat and general chat always use the Socratic model (Ask and Explain keep the selected chat model). It is pulled through Ollama from `hf.co/julsales/logbook-socratic-qwen3-1.7b:Q4_K_M`.
- Each predictive model has an evaluation with and without it: `logbook-ml enem-eval` for the ENEM model; `logbook-ml socratic-eval` compares the Socratic model with the base model under the same current Socratic instruction (RF10).
- Both models are published on **Hugging Face** (decided 2026-11-10), because the app downloads without signing in and this repository is private: the ENEM model as `enem-model.json.gz` in the public model repository `julsales/logbook-enem-model` at a tag, the Socratic model as the GGUF that Ollama pulls from `hf.co/julsales/logbook-socratic-qwen3-1.7b`. A build pins each published version (ENEM: repository, tag and SHA-256, checked after the download); until a trained model is published, its download shows "Not published yet".
- In code, ML-track production Go packages live under `internal/ml/` (`enem`, `enemmodel`, `enemstudy`, `derived`, `labeling`, `validity`, `rageval`, `studystats`), their Wails methods and wiring live in `app_ml.go`, and their frontend lives in `frontend/src/ml/`. Core packages never import `internal/ml/`; only the app wiring does. `internal/rag` stays core because note chat uses it. The offline experiments stay in `ml/src/logbook-ml`.

### Study indicators per ENEM area — 2026-11-08

- The study view carries a small read-only panel: retention, mean FSRS retrievability, and ENEM quiz accuracy per area, plus FSRS log loss versus a constant prediction replayed over the real review log. It is descriptive, computed on demand from existing tables, and marked as real data; it never drives scheduling or quiz adaptation.

### ENEM-derived questions in the quiz and as flashcards — 2026-11-08

- ~~The ENEM dataset is imported inside the app from Settings → Workspace with the native folder picker~~ (superseded 2026-11-10: ENEM questions come inside the downloadable ENEM model, see above). The import and the per-note generation run as cancellable background jobs.
- Derived questions are a quiz source of their own ("Questões do ENEM"), independent of flashcards and of the note-body quiz. They become flashcards only after explicit confirmation, keep their ENEM area and base question id, and ride the existing FSRS review so history can be read per area.
- The app consumes the RF06 filter through the `Check` contract in `ml/docs/plan.md`, using the classifier inside the downloaded ENEM model. A model file that cannot be read leaves pairs `unfiltered` and still served. `rejected` pairs are never served.

### Quizzes are independent of flashcards — 2026-10-08

- A quiz is generated from the reconciled note body or the current selection. It does not read or replay flashcards.
- `propose_quiz` is its own typed tool. A quiz payload rejects flashcard fields, and a flashcard payload rejects quiz fields.
- The note panel starts an offline quiz from the reconciled vault file by blanking one word. Chat quiz start uses the current selection when one is present, and otherwise that same reconciled note. The accepted answer is not readable from the prompt, fenced code is skipped, and this fallback is not the source of truth for model-generated quizzes. Model quizzes are confirmed `propose_quiz` proposals.

### Agent-generated study artifacts — 2026-09-17

- Local chat models may propose flashcards or quiz questions through a typed, allowlisted study-tool contract. Tool calls and schema-constrained JSON are protocol adapters. Quiz and flashcard payloads keep separate shapes and validators.
- Generated flashcards and quizzes always stop at a typed preview. Flashcards are persisted and quiz attempts are started only after an explicit user confirmation; consuming a proposal twice must not duplicate durable study data. Dismissing a typed preview deletes that pending proposal. A missing proposal is not reported as already consumed. Eval rankings recommend a measured model/transport pair and do not replace the user's selected chat model.
- The production protocol default is selected from reproducible local-model evaluations of correctness, safety, and latency. A protocol fallback, if retained, is bounded to one explicit retry and never loops or persists partial output.
- Evaluations cover the compatible chat models already installed on the machine, skip embedding-only models explicitly, do not download weights, and never store note bodies, prompts, or raw model responses in reports.
- Evaluation reports distinguish the global protocol recommendation across evaluated models from the best individual model/protocol pair. Installed models outside the catalog hardware budget are reported as hardware-incompatible and receive no evaluation requests (2026-10-20).

### Generated Wails bindings — 2026-09-15

- Generated bindings remain versioned under `frontend/wailsjs/` for frontend builds and typechecking from a clean clone.
- Ordinary local build/install commands skip binding regeneration and `go.mod` syncing. Regenerate bindings explicitly only after exported Wails methods change.

### Notes, chat, and flashcard presentation — 2026-10-08

- Selecting or creating a note closes the notes list so the editor reclaims that space.
- General chat and note chat keep the newest streamed content in view.
- General chat uses the wider conversation column, and assistant Markdown uses the same body size as user messages.
- Compact delete controls for notes and flashcards are icon buttons with accessible names. Confirmation dialogs stay text buttons.
- Flashcard review history is a collapsed disclosure that shows the entry count.

### Managed background processes — 2026-09-15

- On Windows, Logbook-managed Ollama and hardware-probe subprocesses run without opening visible console windows.

## Shared terminology

Add only terminology that agents and contributors need to use consistently across issues, specs, code, and tests.

- **Side chat / note chat:** AI chat scoped to the active note/selection; it does not silently use cross-note retrieval.
- **General chat:** cross-note RAG chat over indexed notes and approved supplemental knowledge-base documents, with citations.
- **Historical task spec:** completed implementation instructions retained for debugging/rationale; not a current product contract.
- **Focused spec:** a current, topic-specific contract linked by `specs/README.md`.
- **Base question / derived question:** an ENEM question used as generation input, and one of the three question-answer pairs a local LLM generates from it.
- **`questao_valida`:** the binary human label for a derived question (consistent with the answer key, same content, standalone, single correct answer).
- **Study-tool candidate:** the typed, untrusted payload from a local-model protocol adapter. Flashcards and quizzes each have their own shape and validator.

## Superseded decisions

Keep replaced decisions here when their history may explain existing code/tests. Include the replacement date and pointer to the new decision/spec.

- **ENEM dataset import in Settings → Workspace (2026-11-08)** — replaced 2026-11-10: the app carries no dataset; the ENEM questions come inside the downloadable ENEM model. See "ML features are downloadable predictive models".
- **Socratic mode falling back to the current instruction without the fine-tuned model (2026-10-20)** — replaced 2026-11-10: Socratic mode requires the downloaded Socratic model.
- **Classifier embedded in the build (`internal/ml/validity/model`, 2026-11-10 morning, #149)** — replaced the same day by the downloadable ENEM model.
