# Logbook — Project Context

The short index of the **durable user decisions** in force and the shared terminology. Each decision is an ADR in [`docs/decisions/`](docs/decisions/README.md); detailed behavior belongs in the focused specs linked from `specs/README.md`.

## How to record a decision

A durable user decision changes or constrains product behavior, UX, architecture, scope, repository workflow, or shared terminology.

1. Write a new ADR from [`docs/decisions/template.md`](docs/decisions/template.md) with the next number ([0027](docs/decisions/0027-record-decisions-as-adrs.md)).
2. If it replaces a decision, mark the old ADR `Superseded by` the new one and drop it from the list below; it stays in `docs/decisions/`.
3. Reconcile the affected focused spec in the same change, and add the new ADR to the list below as its number and title ([0046](docs/decisions/0046-context-lists-decisions-by-title.md)).

No history, debugging guesses or agent preferences here. `go test ./tests/docs/` checks the size limit and that every ADR in force is listed.

## Decisions in force

**Data and import**
- [0001](docs/decisions/0001-data-ownership-and-recovery.md) Data ownership and recovery.
- [0002](docs/decisions/0002-import-and-pdf-scope.md) Import and PDF scope.

**Study features**
- [0006](docs/decisions/0006-agent-generated-study-artifacts.md) Agent-generated study artifacts.
- [0010](docs/decisions/0010-quizzes-are-independent-of-flashcards.md) Quizzes are independent of flashcards.
- [0011](docs/decisions/0011-notes-chat-and-flashcard-presentation.md) Notes, chat, and flashcard presentation.
- [0020](docs/decisions/0020-study-indicators-per-enem-area.md) Study indicators per ENEM area.
- [0022](docs/decisions/0022-enem-derived-questions-in-the-quiz-and-as-flashcards.md) ENEM-derived questions in the quiz and as flashcards.

**Chat and AI**
- [0015](docs/decisions/0015-chat-generation-controls.md) Chat generation controls.
- [0016](docs/decisions/0016-ai-output-language.md) AI output language.
- [0019](docs/decisions/0019-chat-steer-mode.md) Chat steer mode.
- [0037](docs/decisions/0037-general-chat-is-a-conversation-with-a-new-chat-button.md) General chat is a conversation, with a New chat button.
- [0041](docs/decisions/0041-past-general-chats-can-be-reopened.md) Past general chats can be reopened.
- [0038](docs/decisions/0038-long-general-chats-are-compacted-into-a-rolling-summary.md) Long general chats are compacted into a rolling summary.
- [0039](docs/decisions/0039-the-chat-context-window-fits-the-model-and-gpu.md) The chat context window fits the model and the GPU.
- [0040](docs/decisions/0040-the-note-chat-remembers-the-conversation-like-the-general-chat.md) The note chat remembers the conversation like the general chat.
- [0042](docs/decisions/0042-the-embed-model-comes-with-chat.md) The embedding model downloads with the chat model.
- [0043](docs/decisions/0043-general-chat-sends-only-relevant-notes.md) General chat sends only relevant notes.
- [0044](docs/decisions/0044-the-app-unloads-the-models-it-used-on-close.md) The app unloads the models it used on close.
- [0045](docs/decisions/0045-an-outdated-system-ollama-gets-an-update-prompt.md) An outdated system Ollama gets an update prompt.
- [0005](docs/decisions/0005-managed-background-processes.md) Managed background processes.

**Machine learning**
- [0014](docs/decisions/0014-machine-learning-track-scope-sr1-revision.md) Machine Learning track scope (SR1 revision).
- [0025](docs/decisions/0025-ml-features-are-downloadable-predictive-models.md) ML features are downloadable predictive models.
- [0030](docs/decisions/0030-socratic-mode-falls-back-to-the-current-instruction-without-the-model.md) Socratic mode falls back to the current instruction without the model.
- [0026](docs/decisions/0026-ml-training-lives-in-logbook-ml-the-app-runs-the-models.md) ML training lives in Logbook-ML; the app runs the models.
- [0017](docs/decisions/0017-rag-evaluation.md) RAG evaluation.
- [0031](docs/decisions/0031-derived-question-command-and-alternatives-must-agree.md) Derived question command and alternatives must agree.
- [0032](docs/decisions/0032-the-training-dataset-is-generated-in-logbook-ml.md) The training dataset is generated in Logbook-ML.
- [0033](docs/decisions/0033-sampling-and-labeling-commands-moved-to-logbook-ml.md) Sampling and labeling commands moved to Logbook-ML.
- [0034](docs/decisions/0034-rag-scoring-and-plan-b-pack-moved-to-logbook-ml.md) RAG scoring and the plan B pack moved to Logbook-ML.
- [0035](docs/decisions/0035-notes-are-indexed-incrementally-in-the-background.md) Notes are indexed incrementally in the background.
- [0036](docs/decisions/0036-the-enem-model-declares-its-features-and-the-app-computes-them.md) The ENEM model declares its features and the app computes them.

**Repository and workflow**
- [0003](docs/decisions/0003-documentation-and-agent-context.md) Documentation and agent context.
- [0027](docs/decisions/0027-record-decisions-as-adrs.md) Record decisions as ADRs.
- [0046](docs/decisions/0046-context-lists-decisions-by-title.md) CONTEXT.md lists decisions by title.
- [0007](docs/decisions/0007-engineering-workflow-and-maintainability.md) Engineering workflow and maintainability.
- [0028](docs/decisions/0028-conventional-commits-in-english.md) Conventional Commits in English.
- [0029](docs/decisions/0029-repository-layout.md) Repository layout.
- [0018](docs/decisions/0018-branch-and-pull-request-names-never-name-an-ai-tool.md) Branch and pull request names never name an AI tool.
- [0008](docs/decisions/0008-issue-tracking.md) Issue tracking.
- [0009](docs/decisions/0009-issue-tracking-teams.md) Issue tracking teams.
- [0004](docs/decisions/0004-generated-wails-bindings.md) Generated Wails bindings.
- [0012](docs/decisions/0012-ci-artifact-storage.md) CI artifact storage.

Superseded decisions are listed in [`docs/decisions/README.md`](docs/decisions/README.md).

## Shared terminology

Add only terms that must be used consistently across issues, specs, code and tests.

- **Side chat / note chat:** AI chat scoped to the active note/selection; it does not silently use cross-note retrieval.
- **General chat:** cross-note RAG chat over indexed notes and approved supplemental knowledge-base documents, with citations.
- **Historical task spec:** completed implementation instructions retained for debugging/rationale; not a current product contract.
- **Focused spec:** a current, topic-specific contract linked by `specs/README.md`.
- **ADR:** an Architecture Decision Record in `docs/decisions/`, one durable decision per file.
- **Base question / derived question:** an ENEM question used as generation input, and one of the multiple-choice items (A–E, one key) a local LLM generates from it.
- **`questao_valida`:** the binary human label for a derived question (consistent with the answer key, same content, standalone, single correct answer).
- **Study-tool candidate:** the typed, untrusted payload from a local-model protocol adapter. Flashcards and quizzes each have their own shape and validator.
