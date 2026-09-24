# Phase 5 — Task Breakdown

One pull request per task. Stack each PR on the previous Phase 5 branch (first task stacks on `cursor/phase4-side-chat-ui-32b1`). Implement with strict RED-GREEN-REFACTOR TDD. After any UI-facing task, verify the surface at a desktop width (~1280px) and a narrow width (~375px). Isolated Grok 4.6 review (spec + diff only) before marking a PR ready.

Note-specific side chat already exists (Phase 4 CAG). Do not change it to use general RAG. General chat is a separate full-page surface from the wireframe (`#generalChatContent`).

Vector search must work with `CGO_ENABLED=0` (modernc.org/sqlite, CI). Store embeddings as BLOBs and score in Go (cosine). sqlite-vec remains the documented CGO production target; do not require the extension for tests.

## Tasks

| ID | Branch suffix | Scope |
|----|---------------|--------|
| 01 | `phase5-schema` | SQLite v6 RAG + general-chat tables; mark Phase 5 active |
| 02 | `phase5-chunking` | Split notes into stable chunks with source metadata |
| 03 | `phase5-embeddings` | Embed chunks; skip unchanged hashes; invalidate on edit/delete |
| 04 | `phase5-retrieval` | Cross-note retrieval with citations; never claim unread notes |
| 05 | `phase5-general-chat` | General chat Send over retrieved chunks; modes; delimiters; streaming |
| 06 | `phase5-kb-rag` | Supplemental KB (`ai_source_documents`) in RAG only, not the note list |
| 07 | `phase5-general-chat-ui` | Wireframe general chat page, citations, 1280px + 375px |

Detailed execution specs live in `specs/agents/phase-5/task-NN-*.md`.
