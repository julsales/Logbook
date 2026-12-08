# Decisions

Architecture Decision Records (ADRs) for Logbook: one file per durable decision, numbered in order. The format is in [`template.md`](template.md) and the rules are in [0027](0027-record-decisions-as-adrs.md).

- A new decision is a new file. An accepted decision is never rewritten; a later ADR supersedes it.
- [`CONTEXT.md`](../../CONTEXT.md) lists the decisions in force. This page lists all of them.
- `go test ./tests/docs/` checks the fields, the numbering and the links.

ML training decisions are in [Logbook-ML `docs/decisions/`](https://github.com/Logbook-Team/Logbook-ML/tree/main/docs/decisions).

| ADR | Decision | Date | Status |
| --- | --- | --- | --- |
| [0001](0001-data-ownership-and-recovery.md) | Data ownership and recovery | 2026-09-15 | Accepted |
| [0002](0002-import-and-pdf-scope.md) | Import and PDF scope | 2026-09-15 | Accepted |
| [0003](0003-documentation-and-agent-context.md) | Documentation and agent context | 2026-09-15 | Accepted |
| [0004](0004-generated-wails-bindings.md) | Generated Wails bindings | 2026-09-15 | Accepted |
| [0005](0005-managed-background-processes.md) | Managed background processes | 2026-09-15 | Accepted |
| [0006](0006-agent-generated-study-artifacts.md) | Agent-generated study artifacts | 2026-09-17 | Accepted |
| [0007](0007-engineering-workflow-and-maintainability.md) | Engineering workflow and maintainability | 2026-09-19 | Accepted |
| [0008](0008-issue-tracking.md) | Issue tracking | 2026-09-26 | Accepted |
| [0009](0009-issue-tracking-teams.md) | Issue tracking teams | 2026-09-29 | Accepted |
| [0010](0010-quizzes-are-independent-of-flashcards.md) | Quizzes are independent of flashcards | 2026-10-08 | Accepted |
| [0011](0011-notes-chat-and-flashcard-presentation.md) | Notes, chat, and flashcard presentation | 2026-10-08 | Accepted |
| [0012](0012-ci-artifact-storage.md) | CI artifact storage | 2026-10-20 | Accepted |
| [0013](0013-socratic-mode-falls-back-to-the-current-instruction.md) | Socratic mode falls back to the current instruction | 2026-10-20 | Superseded |
| [0014](0014-machine-learning-track-scope-sr1-revision.md) | Machine Learning track scope (SR1 revision) | 2026-10-20 | Accepted |
| [0015](0015-chat-generation-controls.md) | Chat generation controls | 2026-10-25 | Accepted |
| [0016](0016-ai-output-language.md) | AI output language | 2026-10-25 | Accepted |
| [0017](0017-rag-evaluation.md) | RAG evaluation | 2026-10-25 | Accepted |
| [0018](0018-branch-and-pull-request-names-never-name-an-ai-tool.md) | Branch and pull request names never name an AI tool | 2026-10-25 | Accepted |
| [0019](0019-chat-steer-mode.md) | Chat steer mode | 2026-10-25 | Accepted |
| [0020](0020-study-indicators-per-enem-area.md) | Study indicators per ENEM area | 2026-11-08 | Accepted |
| [0021](0021-enem-dataset-imported-in-settings.md) | ENEM dataset imported in Settings | 2026-11-08 | Superseded |
| [0022](0022-enem-derived-questions-in-the-quiz-and-as-flashcards.md) | ENEM-derived questions in the quiz and as flashcards | 2026-11-08 | Accepted |
| [0023](0023-classifier-embedded-in-the-build.md) | Classifier embedded in the build | 2026-11-10 | Superseded |
| [0024](0024-ml-work-that-is-not-app-code-lives-in-ml.md) | ML work that is not app code lives in ml/ | 2026-11-10 | Superseded |
| [0025](0025-ml-features-are-downloadable-predictive-models.md) | ML features are downloadable predictive models | 2026-11-10 | Accepted |
| [0026](0026-ml-training-lives-in-logbook-ml-the-app-runs-the-models.md) | ML training lives in Logbook-ML; the app runs the models | 2026-11-16 | Accepted |
| [0027](0027-record-decisions-as-adrs.md) | Record decisions as ADRs | 2026-11-16 | Accepted |
| [0028](0028-conventional-commits-in-english.md) | Conventional Commits in English | 2026-11-16 | Accepted |
| [0029](0029-repository-layout.md) | Repository layout | 2026-11-16 | Accepted |
| [0030](0030-socratic-mode-falls-back-to-the-current-instruction-without-the-model.md) | Socratic mode falls back to the current instruction without the model | 2026-11-16 | Accepted |
| [0031](0031-derived-question-command-and-alternatives-must-agree.md) | Derived question command and alternatives must agree | 2026-11-23 | Accepted |
| [0032](0032-the-training-dataset-is-generated-in-logbook-ml.md) | The training dataset is generated in Logbook-ML | 2026-11-23 | Accepted |
| [0033](0033-sampling-and-labeling-commands-moved-to-logbook-ml.md) | Sampling and labeling commands moved to Logbook-ML | 2026-11-24 | Accepted |
| [0034](0034-rag-scoring-and-plan-b-pack-moved-to-logbook-ml.md) | RAG scoring and the plan B pack moved to Logbook-ML | 2026-11-26 | Accepted |
| [0035](0035-notes-are-indexed-incrementally-in-the-background.md) | Notes are indexed incrementally in the background | 2026-11-25 | Accepted |
| [0036](0036-the-enem-model-declares-its-features-and-the-app-computes-them.md) | The ENEM model declares its features and the app computes them | 2026-11-29 | Accepted |
| [0037](0037-general-chat-is-a-conversation-with-a-new-chat-button.md) | General chat is a conversation, with a New chat button | 2026-12-02 | Accepted |
| [0038](0038-long-general-chats-are-compacted-into-a-rolling-summary.md) | Long general chats are compacted into a rolling summary | 2026-12-02 | Accepted |
| [0039](0039-the-chat-context-window-fits-the-model-and-gpu.md) | The chat context window fits the model and the GPU | 2026-12-02 | Accepted |
| [0040](0040-the-note-chat-remembers-the-conversation-like-the-general-chat.md) | The note chat remembers the conversation like the general chat | 2026-12-02 | Accepted |
| [0041](0041-past-general-chats-can-be-reopened.md) | Past general chats can be reopened | 2026-12-02 | Accepted |
| [0042](0042-the-embed-model-comes-with-chat.md) | The embedding model downloads with the chat model | 2026-12-02 | Accepted |
| [0047](0047-first-run-setup-shows-once.md) | First-run setup shows once | 2026-12-05 | Accepted |
| [0048](0048-a-notebook-is-a-folder.md) | A notebook is a folder | 2026-12-05 | Accepted |
| [0049](0049-review-advances-with-next-and-study-comes-first.md) | A review advances with Next, and Study comes first | 2026-12-05 | Accepted |
| [0050](0050-note-text-size-is-a-saved-preference.md) | Note text size is a saved preference | 2026-12-05 | Accepted |
| [0051](0051-the-chat-model-is-switched-in-the-chats-and-settings.md) | The chat model is switched in the chats and in Settings | 2026-12-06 | Accepted |
| [0052](0052-a-quiz-is-a-saved-artifact-of-its-note.md) | A quiz is a saved artifact of its note | 2026-12-05 | Accepted |
| [0054](0054-the-interface-is-in-english-and-brazilian-portuguese.md) | The interface is in English and Brazilian Portuguese | 2026-12-06 | Accepted |
| [0054](0054-deleted-notebooks-and-notes-go-to-a-trash-for-30-days.md) | Deleted notebooks and notes go to a trash for 30 days | 2026-12-06 | Accepted |
