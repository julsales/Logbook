# Logbook — Project Context

The short index of the **durable user decisions** in force and the shared terminology. Each decision lives in its own ADR under [`docs/decisions/`](docs/decisions/README.md); this file only says which ones are in force and what they are about. Detailed behavior belongs in the focused spec linked from `specs/README.md`.

## How to record a decision

A durable user decision changes or constrains product behavior, UX, architecture, scope, repository workflow, or shared terminology.

1. Write a new ADR from [`docs/decisions/template.md`](docs/decisions/template.md) with the next number ([0027](docs/decisions/0027-record-decisions-as-adrs.md)).
2. If it replaces a decision, mark the old ADR `Superseded by` the new one and remove the old one from the list below. Superseded decisions stay in `docs/decisions/`, never here.
3. Reconcile the affected focused spec in the same change, and add the new ADR to the list below.

Do not add history, debugging guesses, or agent preferences here. `go test ./tests/docs/` keeps this file under its size limit and checks that every ADR in force is listed.

## Decisions in force

**Data and import**
- [0001](docs/decisions/0001-data-ownership-and-recovery.md) Markdown owns note bodies, SQLite owns app state; conflicts keep a recovery snapshot.
- [0002](docs/decisions/0002-import-and-pdf-scope.md) Selectable-text PDF only; OCR is expansion scope.
- [0047](docs/decisions/0047-first-run-setup-shows-once.md) First-run setup shows once
- [0048](docs/decisions/0048-a-notebook-is-a-folder.md) A notebook is a folder
- [0050](docs/decisions/0050-note-text-size-is-a-saved-preference.md) Note text size is a saved preference

**Study features**
- [0006](docs/decisions/0006-agent-generated-study-artifacts.md) Models propose flashcards and quizzes through typed tools; nothing persists without confirmation.
- [0010](docs/decisions/0010-quizzes-are-independent-of-flashcards.md) Quizzes come from the note, not from flashcards.
- [0011](docs/decisions/0011-notes-chat-and-flashcard-presentation.md) Notes, chat and flashcard layout details.
- [0020](docs/decisions/0020-study-indicators-per-enem-area.md) Read-only study indicators per ENEM area.
- [0022](docs/decisions/0022-enem-derived-questions-in-the-quiz-and-as-flashcards.md) ENEM-derived questions as a quiz source and, after confirmation, flashcards.
- [0049](docs/decisions/0049-review-advances-with-next-and-study-comes-first.md) A review advances with Next, and Study comes first

**Chat and AI**
- [0015](docs/decisions/0015-chat-generation-controls.md) Generation shows at once, can be stopped, and keeps running in the background.
- [0016](docs/decisions/0016-ai-output-language.md) One AI output language for new chat replies and study artifacts.
- [0019](docs/decisions/0019-chat-steer-mode.md) Sending while a reply generates steers it instead of queueing.
- [0037](docs/decisions/0037-general-chat-is-a-conversation-with-a-new-chat-button.md) General chat is a conversation, with a New chat button.
- [0041](docs/decisions/0041-past-general-chats-can-be-reopened.md) General chat has a History list; reopening a conversation continues its history and summary.
- [0038](docs/decisions/0038-long-general-chats-are-compacted-into-a-rolling-summary.md) Long general chats fold older messages into a rolling summary; the newest 8 stay verbatim.
- [0039](docs/decisions/0039-the-chat-context-window-fits-the-model-and-gpu.md) The chat context window fits the model and the GPU.
- [0040](docs/decisions/0040-the-note-chat-remembers-the-conversation-like-the-general-chat.md) The note chat remembers the conversation like the general chat.
- [0042](docs/decisions/0042-the-embed-model-comes-with-chat.md) Chat downloads add `nomic-embed-text`.
- [0005](docs/decisions/0005-managed-background-processes.md) Managed subprocesses open no console windows on Windows.

**Machine learning**
- [0014](docs/decisions/0014-machine-learning-track-scope-sr1-revision.md) ML track scope; the contract lives in Logbook-ML.
- [0025](docs/decisions/0025-ml-features-are-downloadable-predictive-models.md) The ENEM model and the Socratic model are downloads. The ENEM model turns its features on; the Socratic model upgrades Socratic mode, which otherwise uses the current instruction ([0030](docs/decisions/0030-socratic-mode-falls-back-to-the-current-instruction-without-the-model.md)).
- [0026](docs/decisions/0026-ml-training-lives-in-logbook-ml-the-app-runs-the-models.md) Training lives in Logbook-ML; this repository runs the models. What goes where: [`docs/ml.md`](docs/ml.md).
- [0017](docs/decisions/0017-rag-evaluation.md) RAG evaluation protocol (RF08), with human raters only.
- [0031](docs/decisions/0031-derived-question-command-and-alternatives-must-agree.md) Derived questions: complete command, alternatives share one grammatical form that completes it.
- [0032](docs/decisions/0032-the-training-dataset-is-generated-in-logbook-ml.md) The training dataset is generated in Logbook-ML; this repository keeps only the runtime generator.
- [0033](docs/decisions/0033-sampling-and-labeling-commands-moved-to-logbook-ml.md) Sampling, report and labeling commands moved to Logbook-ML; `classify-features` and `bench` stay.
- [0034](docs/decisions/0034-rag-scoring-and-plan-b-pack-moved-to-logbook-ml.md) `rag-score` and `planb-pack` moved to Logbook-ML; `enem-retrieve` removed.
- [0035](docs/decisions/0035-notes-are-indexed-incrementally-in-the-background.md) Notes are chunked and embedded incrementally in the background when created, edited, imported or deleted.
- [0036](docs/decisions/0036-the-enem-model-declares-its-features-and-the-app-computes-them.md) The ENEM model lists its features by name; the app computes the embedding and lexical features and runs LightGBM and XGBoost.

**Repository and workflow**
- [0003](docs/decisions/0003-documentation-and-agent-context.md) Focused specs, history kept for reference only.
- [0027](docs/decisions/0027-record-decisions-as-adrs.md) Decisions are ADRs; this file is only an index.
- [0007](docs/decisions/0007-engineering-workflow-and-maintainability.md) RED-GREEN-REFACTOR, cohesive modules, low complexity.
- [0028](docs/decisions/0028-conventional-commits-in-english.md) Conventional Commits in English.
- [0029](docs/decisions/0029-repository-layout.md) Where tests live; local tool output stays out of git.
- [0018](docs/decisions/0018-branch-and-pull-request-names-never-name-an-ai-tool.md) No AI tool names in branches or pull requests.
- [0008](docs/decisions/0008-issue-tracking.md), [0009](docs/decisions/0009-issue-tracking-teams.md) Linear is the tracker, in the `Engineering` team, synced with `Logbook-Team/Logbook`.
- [0004](docs/decisions/0004-generated-wails-bindings.md) Generated Wails bindings stay versioned.
- [0012](docs/decisions/0012-ci-artifact-storage.md) Short-lived PR artifacts, cleaned on close.

Superseded decisions are listed in [`docs/decisions/README.md`](docs/decisions/README.md).

## Shared terminology

Add only terminology that agents and contributors need to use consistently across issues, specs, code, and tests.

- **Side chat / note chat:** AI chat scoped to the active note/selection; it does not silently use cross-note retrieval.
- **General chat:** cross-note RAG chat over indexed notes and approved supplemental knowledge-base documents, with citations.
- **Historical task spec:** completed implementation instructions retained for debugging/rationale; not a current product contract.
- **Focused spec:** a current, topic-specific contract linked by `specs/README.md`.
- **ADR:** an Architecture Decision Record in `docs/decisions/`, one durable decision per file.
- **Base question / derived question:** an ENEM question used as generation input, and one of the multiple-choice items (A–E, one key) a local LLM generates from it.
- **`questao_valida`:** the binary human label for a derived question (consistent with the answer key, same content, standalone, single correct answer).
- **Study-tool candidate:** the typed, untrusted payload from a local-model protocol adapter. Flashcards and quizzes each have their own shape and validator.
