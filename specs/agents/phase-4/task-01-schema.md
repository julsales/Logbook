# Phase 4 Task 01 — Chat cache schema

## Goal

Add SQLite migration **v5** for note-scoped side chat persistence and mark the repo active phase as Phase 4. No LLM calls, no UI.

## Schema (parameterized SQL only)

`chat_threads`

- `id` INTEGER PRIMARY KEY AUTOINCREMENT
- `note_id` INTEGER NOT NULL REFERENCES `notes(id)` ON DELETE CASCADE
- `created_at` TEXT NOT NULL DEFAULT CURRENT_TIMESTAMP
- `updated_at` TEXT NOT NULL DEFAULT CURRENT_TIMESTAMP
- unique index on `note_id` (one side-chat thread per note in MVP)

`chat_messages`

- `id` INTEGER PRIMARY KEY AUTOINCREMENT
- `thread_id` INTEGER NOT NULL REFERENCES `chat_threads(id)` ON DELETE CASCADE
- `role` TEXT NOT NULL  — `user` | `assistant`
- `mode` TEXT NOT NULL DEFAULT 'ask'  — `ask` | `explain` | `socratic`
- `body` TEXT NOT NULL DEFAULT ''
- `created_at` TEXT NOT NULL DEFAULT CURRENT_TIMESTAMP
- index on `(thread_id, created_at)`

Reuse existing `settings` for the chat pre-prompt key later (`chat.preprompt`). Do not add a second settings table.

## Wiring

- Add `migrations/sqlite/005_phase_four.sql`
- Embed and register it in `migrations/sqlite/migrations.go` as version 5
- Extend workspace schema tests to assert the two tables and indexes exist after `OpenWorkspace`
- Exercise chat schema constraints in tests: unique `note_id`, foreign-key cascades, NOT NULL columns, and `mode`/`body` defaults
- Update root `AGENTS.md` and `specs/agents/index.md` **Current phase** to Phase 4 — Note-Specific Chat
- Add this `tasks.md` and the Phase 4 task spec files in the same change if they are not already committed

## TDD

1. Write a failing schema assertion test first.
2. Run it; confirm it fails because tables are missing.
3. Add the smallest SQL + embed wiring that passes.
4. Keep tests green.

## Forbidden

- No `internal/phase4` folders
- No LLM client, streaming, or frontend chat UI in this PR
- No general RAG tables (`chunks`, embeddings) — those are Phase 5
