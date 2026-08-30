# Phase 3 Task 01 — AI cache schema

## Goal

Add SQLite migration **v4** for Phase 3 AI caches and mark the repo active phase as Phase 3. No Ollama process, no UI, no LLM calls.

## Schema (parameterized SQL only; this file is DDL)

`note_summaries`

- `note_id` INTEGER PRIMARY KEY REFERENCES `notes(id)` ON DELETE CASCADE
- `markdown` TEXT NOT NULL DEFAULT ''
- `source_hash` TEXT NOT NULL DEFAULT ''  — content hash of the note body used to generate the summary
- `updated_at` TEXT NOT NULL DEFAULT CURRENT_TIMESTAMP

`ai_study_artifacts`

- `id` INTEGER PRIMARY KEY AUTOINCREMENT
- `note_id` INTEGER NOT NULL REFERENCES `notes(id)` ON DELETE CASCADE
- `kind` TEXT NOT NULL  — `explain` | `selection_summary` | `flashcard_draft`
- `markdown` TEXT NOT NULL DEFAULT ''
- `source_hash` TEXT NOT NULL DEFAULT ''
- `created_at` TEXT NOT NULL DEFAULT CURRENT_TIMESTAMP
- `updated_at` TEXT NOT NULL DEFAULT CURRENT_TIMESTAMP
- index on `(note_id, kind)`

`ai_source_documents`

- `id` INTEGER PRIMARY KEY AUTOINCREMENT
- `title` TEXT NOT NULL
- `rel_path` TEXT NOT NULL  — path relative to app-managed storage; never a user-typed raw import path in later UX
- `content_hash` TEXT NOT NULL DEFAULT ''
- `created_at` TEXT NOT NULL DEFAULT CURRENT_TIMESTAMP
- unique index on `rel_path`

Existing `settings` table is reused for selected model IDs later. Do not add a second settings table.

## Wiring

- Add `migrations/sqlite/004_phase_three.sql`
- Embed and register it in `migrations/sqlite/migrations.go` as version 4
- Extend `TestOpenWorkspaceCreatesPhaseOneSchema` (or add a sibling test) to assert the three tables and indexes exist after `OpenWorkspace`
- Update root `AGENTS.md` and `specs/agents/index.md` **Current phase** to Phase 3 — Local AI Study Tools

## TDD

1. Write a failing migration/schema assertion test first.
2. Run it; confirm it fails because tables are missing.
3. Add the smallest SQL + embed wiring that passes.
4. Keep tests green.

## Forbidden

- No `internal/phase3` folders
- No Ollama binary, HTTP client, or frontend panel in this PR
- No emojis in UI (N/A — no UI)
