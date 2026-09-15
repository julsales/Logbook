# Phase 3 — Task Breakdown

One pull request per task. Stack each PR on the previous Phase 3 branch (first task stacks on `cursor/phase2-integration-32b1`). Implement with strict RED-GREEN-REFACTOR TDD. After any UI-facing task, verify the surface at a desktop width (~1280px) and a narrow width (~375px).

Do not implement Phase 4/5 (side chat RAG, BYOK, general chat). PDF knowledge-base import in Task 9 is **reference material for note-scoped AI**, not Phase 5 general RAG chat.

## Tasks

| ID | Branch suffix | Scope |
|----|---------------|--------|
| 01 | `phase3-schema` | SQLite v4 cache tables + mark Phase 3 active |
| 02 | `phase3-ollama-lifecycle` | Extract/spawn/health-check/shutdown; bind `127.0.0.1`; reject `0.0.0.0` |
| 03 | `phase3-models-hardware` | Official Ollama catalog + dynamic VRAM/RAM fit + tool-calling preference |
| 04 | `phase3-model-download` | `ollama pull` selected chat model + `nomic-embed-text`; Wails progress events |
| 05 | `phase3-llm-client` | OpenAI-compatible client; prompt delimiters; log redaction |
| 06 | `phase3-summaries` | Generate/cache/edit note summaries; regenerate only on demand or content hash change |
| 07 | `phase3-study-actions` | Summarize selection, explain selection, draft flashcards (same flashcard schema) |
| 08 | `phase3-ai-panel` | 340px drawer, Ollama status, disabled path, responsive layout |
| 09 | `phase3-pdf-kb` | PDF import outside editable note list for local AI context |
| 10 | `phase3-anki-apkg` | Real Anki `.apkg` export replacing TSV-only compatibility |

Detailed execution specs live in `specs/agents/phase-3/task-NN-*.md`.
