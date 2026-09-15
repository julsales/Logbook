# Phase 4 — Task Breakdown

One pull request per task. Stack each PR on the previous Phase 4 branch (first task stacks on `cursor/phase3-anki-apkg-32b1`). Implement with strict RED-GREEN-REFACTOR TDD. After any UI-facing task, verify the surface at a desktop width (~1280px) and a narrow width (~375px). Isolated Grok 4.6 review (spec + diff only) before marking a PR ready.

Do not implement Phase 5 general RAG chat, supplemental KB search, BYOK, or multi-note retrieval. Side chat is CAG over the currently open note only.

## Tasks

| ID | Branch suffix | Scope |
|----|---------------|--------|
| 01 | `phase4-schema` | SQLite v5 chat tables + mark Phase 4 active |
| 02 | `phase4-cag-context` | Active-note CAG builder; selection + minimal surround; exclude other notes |
| 03 | `phase4-chat-modes` | Ask / Explain / Socratic reply styles on the same note-scoped context |
| 04 | `phase4-preprompts` | Chat-only pre-prompts; must not affect summaries, flashcards, quizzes |
| 05 | `phase4-streaming` | Token/stream Wails events; UI never blocks |
| 06 | `phase4-chat-actions` | Chat-triggered summarize/explain/draft flashcards/start quiz; confirm before saving cards |
| 07 | `phase4-side-chat-ui` | Note side chat drawer (wireframe), modes, confirm UI, 1280px + 375px |

Detailed execution specs live in `specs/agents/phase-4/task-NN-*.md`.
