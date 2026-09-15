# Phase 5 Task 01 — RAG and general-chat schema

## Goal

Add SQLite migration **v6** for cross-note RAG persistence and general chat history. Mark the repo active phase as Phase 5. No LLM calls, no UI.

## Schema (parameterized SQL only)

`rag_chunks`

- `id` INTEGER PRIMARY KEY AUTOINCREMENT
- `source_kind` TEXT NOT NULL — `note` | `kb`
- `source_id` INTEGER NOT NULL
- `chunk_index` INTEGER NOT NULL
- `text` TEXT NOT NULL
- `source_hash` TEXT NOT NULL DEFAULT ''
- `created_at` TEXT NOT NULL DEFAULT CURRENT_TIMESTAMP
- `updated_at` TEXT NOT NULL DEFAULT CURRENT_TIMESTAMP
- unique index `idx_rag_chunks_source` on `(source_kind, source_id, chunk_index)`

`rag_embeddings`

- `chunk_id` INTEGER PRIMARY KEY REFERENCES `rag_chunks(id)` ON DELETE CASCADE
- `model_id` TEXT NOT NULL
- `vector` BLOB NOT NULL
- `dims` INTEGER NOT NULL
- `updated_at` TEXT NOT NULL DEFAULT CURRENT_TIMESTAMP

`general_chat_threads`

- `id` INTEGER PRIMARY KEY AUTOINCREMENT
- `created_at` TEXT NOT NULL DEFAULT CURRENT_TIMESTAMP
- `updated_at` TEXT NOT NULL DEFAULT CURRENT_TIMESTAMP

`general_chat_messages`

- `id` INTEGER PRIMARY KEY AUTOINCREMENT
- `thread_id` INTEGER NOT NULL REFERENCES `general_chat_threads(id)` ON DELETE CASCADE
- `role` TEXT NOT NULL — `user` | `assistant`
- `mode` TEXT NOT NULL DEFAULT 'ask'
- `body` TEXT NOT NULL DEFAULT ''
- `created_at` TEXT NOT NULL DEFAULT CURRENT_TIMESTAMP
- index `idx_general_chat_messages_thread_created_at` on `(thread_id, created_at)`

`general_chat_citations`

- `id` INTEGER PRIMARY KEY AUTOINCREMENT
- `message_id` INTEGER NOT NULL REFERENCES `general_chat_messages(id)` ON DELETE CASCADE
- `source_kind` TEXT NOT NULL
- `source_id` INTEGER NOT NULL
- `chunk_id` INTEGER REFERENCES `rag_chunks(id)` ON DELETE SET NULL
- `title` TEXT NOT NULL DEFAULT ''
- index `idx_general_chat_citations_message_id` on `(message_id)`

Do not add a second settings table. Reuse `ai_source_documents` for supplemental KB (already exists).

## Wiring

- Add `migrations/sqlite/006_phase_five.sql`
- Embed and register it in `migrations/sqlite/migrations.go` as version 6
- Extend workspace schema tests to assert the new tables and indexes exist after `OpenWorkspace`
- Exercise `ON DELETE CASCADE` (embeddings, messages, citations) and `ON DELETE SET NULL` (`general_chat_citations.chunk_id`)
- Update root `AGENTS.md` and `specs/agents/index.md` **Current phase** to Phase 5 — General RAG Chat
- Add this `tasks.md` and the Phase 5 task spec files in the same change if they are not already committed

## TDD

1. Write a failing schema assertion test first.
2. Run it; confirm it fails because tables are missing.
3. Add the smallest SQL + embed wiring that passes.
4. Keep tests green.

## Forbidden

- No `internal/phase5` folders
- No chunker, embedder, retriever, or frontend in this PR
- Do not alter Phase 4 `chat_threads` / `chat_messages` (side chat stays note-scoped)
