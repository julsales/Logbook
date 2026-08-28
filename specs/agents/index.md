# Logbook — Agent Map

This folder splits Logbook agent instructions by build phase.

## Loading Order

Always load:

1. `AGENTS.md` (repo root) — universal project rules
2. The active phase file
3. Linked consolidated specs referenced by that phase
4. `DESIGN.md` (repo root) only for UI/layout/visual work

## Active Phase

**Current phase:** Phase 3 — Local AI Study Tools

Phase 2 study loop is complete; Phase 3 adds embedded Ollama, hardware detection, model download, summaries, AI panel, and note-scoped AI study actions.

Update both this file and root `AGENTS.md` when moving phases.

## Phase Files

- [[Projects/Logbook/specs/agents/phase-1/AGENTS|Phase 1 Agent]] — Wails foundation, workspace create/open, manual note CRUD, Obsidian/TXT/PDF import, SQLite, editor, Markdown/TXT/JSON/Anki/PDF export, and future-ready review schema.
- [[Projects/Logbook/specs/agents/phase-2/AGENTS|Phase 2 Agent]] — editable flashcards, manual flashcard CRUD, FSRS flashcard scheduling, due queue, review history, and basic quiz/practice.
- [[Projects/Logbook/specs/agents/phase-3/AGENTS|Phase 3 Agent]] — embedded Ollama, hardware detection, model auto-download, summaries, AI panel, and note-scoped AI study actions.
- [[Projects/Logbook/specs/agents/phase-4/AGENTS|Phase 4 Agent]] — note-specific side chat, CAG over the active note/selection, Ask/Explain/Socratic modes, chat-triggered study actions.
- [[Projects/Logbook/specs/agents/phase-5/AGENTS|Phase 5 Agent]] — general RAG over indexed notes, supplemental KB, citations, and approved expansion features after the core loop is stable.

## Maintenance Rules

- Shared architecture/security/performance invariants belong in the root `AGENTS.md`.
- Phase-specific implementation scope belongs in that phase's `AGENTS.md`.
- Product rules belong in `specs/business-rules/consolidated.md`.
- Technical details belong in `specs/technical/consolidated.md`.
- Roadmap and feature lists belong in `specs/features/consolidated.md`.
- Design tokens belong only in the root `DESIGN.md`.
- Avoid copying large consolidated spec sections into agent files. Link to them and add only the execution constraints an agent needs.

## Quick Spec Links

- [[Projects/Logbook/specs/technical/consolidated|Technical Specifications]]
- [[Projects/Logbook/specs/features/consolidated|Features & Roadmap]]
- [[Projects/Logbook/specs/business-rules/consolidated|Business Rules]]
- [[DESIGN|Design System]]
