# Specs Router

Use this file to select the **smallest current context set** for a task. Do not preload every spec.

Always read root `CONTEXT.md` first: it says how decisions are recorded, and `go run ./cmd/adr list` lists the decisions in force, each one an ADR in `docs/decisions/`.

| Task area | Load these current specs |
| --- | --- |
| Notes, workspaces, import/export, reconciliation | `features/notes-and-files.md`, `business-rules/core.md`, `technical/storage-filesystem.md` |
| Flashcards, FSRS, quizzes, study artifacts | `features/study.md`, `business-rules/study.md` |
| Ollama, model management, summaries | `features/ai-and-chat.md`, `business-rules/ai.md`, `technical/local-ai.md`, `technical/security.md` |
| Side chat, general chat, embeddings/RAG/KB | `features/ai-and-chat.md`, `business-rules/ai.md`, `technical/chat-rag.md`, `technical/security.md` |
| RF08 retrieval and human answer evaluation | `technical/rag-evaluation.md`, `technical/chat-rag.md`, `../docs/rag/README.md` |
| ML track: ENEM-derived questions, classifier, Socratic model, ML/RAG evaluation | contract in [Logbook-ML](https://github.com/Logbook-Team/Logbook-ML) (`docs/specs/ml-track.md`), plus `features/study.md` or `technical/chat-rag.md` for the affected surface; [`../docs/ml.md`](../docs/ml.md) says which repository a change belongs in |
| Cross-cutting architecture/repository structure | `technical/architecture.md`; add `technical/security.md` when trust boundaries change |
| Linux/Windows packaging and releases | `features/distribution.md`, `technical/packaging.md` |
| Deferred/commercial expansion | `business-rules/expansion.md` plus the focused spec for the affected feature |
| UI visual-system changes | the relevant feature spec plus root `DESIGN.md` |

## Historical context

When fixing a regression or explaining why a test/API boundary exists, consult only the specific relevant file under `history/`. Historical phase/task docs preserve original implementation intent but are **not current source of truth**.

Examples:

- RAG retrieval regression → `history/phase-5/task-04-retrieval.md`.
- Ollama model lifecycle regression → the relevant `history/phase-3/task-*.md`.
- Phase 1 save/reconciliation regression → `history/phase-1/hardening-plan.md`.

## Compatibility indexes

`features/consolidated.md`, `business-rules/consolidated.md`, and `technical/consolidated.md` remain lightweight indexes for old links. Add current behavior to focused files, not by growing those indexes back into monoliths.

Dated `*/changelog/` files preserve decision history and rationale. They do not replace the focused current contract.
