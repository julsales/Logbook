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
- [0001](docs/decisions/0001-data-ownership-and-recovery.md) Data ownership and recovery
- [0002](docs/decisions/0002-import-and-pdf-scope.md) Import and PDF scope
- [0047](docs/decisions/0047-first-run-setup-shows-once.md) First-run setup shows once
- [0048](docs/decisions/0048-a-notebook-is-a-folder.md) A notebook is a folder ([0054](docs/decisions/0054-deleted-notebooks-and-notes-go-to-a-trash-for-30-days.md))
- [0054](docs/decisions/0054-deleted-notebooks-and-notes-go-to-a-trash-for-30-days.md) Deleted notebooks and notes go to a trash for 30 days
- [0050](docs/decisions/0050-note-text-size-is-a-saved-preference.md) Note text size is a saved preference
- [0054](docs/decisions/0054-the-interface-is-in-english-and-brazilian-portuguese.md) The interface is in English and Brazilian Portuguese

**Study features**
- [0006](docs/decisions/0006-agent-generated-study-artifacts.md) Agent-generated study artifacts
- [0010](docs/decisions/0010-quizzes-are-independent-of-flashcards.md) Quizzes are independent of flashcards
- [0011](docs/decisions/0011-notes-chat-and-flashcard-presentation.md) Notes, chat, and flashcard presentation
- [0020](docs/decisions/0020-study-indicators-per-enem-area.md) Study indicators per ENEM area
- [0022](docs/decisions/0022-enem-derived-questions-in-the-quiz-and-as-flashcards.md) ENEM-derived questions in the quiz and as flashcards
- [0052](docs/decisions/0052-a-quiz-is-a-saved-artifact-of-its-note.md) A quiz is a saved artifact of its note
- [0049](docs/decisions/0049-review-advances-with-next-and-study-comes-first.md) A review advances with Next, and Study comes first

**Chat and AI**
- [0015](docs/decisions/0015-chat-generation-controls.md) Chat generation controls
- [0016](docs/decisions/0016-ai-output-language.md) AI output language
- [0019](docs/decisions/0019-chat-steer-mode.md) Chat steer mode
- [0037](docs/decisions/0037-general-chat-is-a-conversation-with-a-new-chat-button.md) General chat is a conversation, with a New chat button
- [0041](docs/decisions/0041-past-general-chats-can-be-reopened.md) Past general chats can be reopened
- [0038](docs/decisions/0038-long-general-chats-are-compacted-into-a-rolling-summary.md) Long general chats are compacted into a rolling summary
- [0039](docs/decisions/0039-the-chat-context-window-fits-the-model-and-gpu.md) The chat context window fits the model and the GPU
- [0040](docs/decisions/0040-the-note-chat-remembers-the-conversation-like-the-general-chat.md) The note chat remembers the conversation like the general chat
- [0042](docs/decisions/0042-the-embed-model-comes-with-chat.md) Chat downloads add `nomic-embed-text`.
- [0051](docs/decisions/0051-the-chat-model-is-switched-in-the-chats-and-settings.md) Model picker only in chats and Settings.
- [0005](docs/decisions/0005-managed-background-processes.md) Managed background processes

**Machine learning**
- [0014](docs/decisions/0014-machine-learning-track-scope-sr1-revision.md) Machine Learning track scope (SR1 revision)
- [0025](docs/decisions/0025-ml-features-are-downloadable-predictive-models.md) ML features are downloadable predictive models ([0030](docs/decisions/0030-socratic-mode-falls-back-to-the-current-instruction-without-the-model.md))
- [0026](docs/decisions/0026-ml-training-lives-in-logbook-ml-the-app-runs-the-models.md) ML training lives in Logbook-ML; the app runs the models
- [0017](docs/decisions/0017-rag-evaluation.md) RAG evaluation
- [0031](docs/decisions/0031-derived-question-command-and-alternatives-must-agree.md) Derived question command and alternatives must agree
- [0032](docs/decisions/0032-the-training-dataset-is-generated-in-logbook-ml.md) The training dataset is generated in Logbook-ML
- [0033](docs/decisions/0033-sampling-and-labeling-commands-moved-to-logbook-ml.md) Sampling and labeling commands moved to Logbook-ML
- [0034](docs/decisions/0034-rag-scoring-and-plan-b-pack-moved-to-logbook-ml.md) RAG scoring and the plan B pack moved to Logbook-ML
- [0035](docs/decisions/0035-notes-are-indexed-incrementally-in-the-background.md) Notes are indexed incrementally in the background
- [0036](docs/decisions/0036-the-enem-model-declares-its-features-and-the-app-computes-them.md) The ENEM model declares its features and the app computes them

**Repository and workflow**
- [0003](docs/decisions/0003-documentation-and-agent-context.md) Documentation and agent context
- [0027](docs/decisions/0027-record-decisions-as-adrs.md) Record decisions as ADRs
- [0007](docs/decisions/0007-engineering-workflow-and-maintainability.md) Engineering workflow and maintainability
- [0028](docs/decisions/0028-conventional-commits-in-english.md) Conventional Commits in English
- [0029](docs/decisions/0029-repository-layout.md) Repository layout
- [0018](docs/decisions/0018-branch-and-pull-request-names-never-name-an-ai-tool.md) No AI tool names in branches or pull requests.
- [0008](docs/decisions/0008-issue-tracking.md), [0009](docs/decisions/0009-issue-tracking-teams.md) Linear is the tracker, in the `Engineering` team, synced with `Logbook-Team/Logbook`.
- [0004](docs/decisions/0004-generated-wails-bindings.md) Generated Wails bindings
- [0012](docs/decisions/0012-ci-artifact-storage.md) CI artifact storage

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
