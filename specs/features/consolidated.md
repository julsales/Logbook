---
topic: Logbook — Feature Contract
project: Logbook
updated: 2026-09-15
version: current
---

# Logbook — Feature Contract

This document describes durable product behavior and current scope. It is not an implementation-phase roadmap. Planned work should be tracked in GitHub Issues/PRs instead of adding another phase plan here.

## 1. Current core capabilities

### Notes and workspaces

- Create/open a local workspace.
- Create, edit, save, recover, and delete notes while keeping note bodies as editable Markdown files.
- Organize notes with tags and source metadata.
- Detect/reconcile external changes to managed Markdown without silently discarding user content.
- Keep app-managed state in local SQLite storage.

### Import

- Import Obsidian/Markdown folders through a native folder picker.
- Import TXT/Markdown files through a native file picker.
- Import selectable-text PDFs; image-only PDFs require future OCR support.
- Imported content is treated as untrusted input and must pass path/content safety checks.
- Obsidian import does not write back to the source vault.

### Export

- Preserve portable user data through text/Markdown-oriented exports.
- Support PDF export for readable/shareable output.
- Support Anki-compatible export, including real `.apkg` generation in addition to compatibility paths already retained by the app.

### Flashcards and review

- Create/edit/delete/reorder flashcards associated with notes.
- Review due cards using FSRS and Again/Hard/Good/Easy ratings.
- Preserve local review history and scheduling state.
- AI-generated card drafts must remain editable before/after persistence.

### Quizzes

- Generate and run practice quizzes from study content.
- Quiz attempts are generated practice artifacts rather than hand-edited documents.
- Starting a quiz from chat/study UI must keep the attempt scoped to the correct note.

### Local AI

- Use a local Ollama runtime managed by Logbook.
- Recommend compatible chat models based on detected hardware and supported catalog metadata.
- Download/cancel/remove supported models from the app.
- Generate editable note summaries and study artifacts.
- Keep app startup separate from first-time engine/model download work.

### Note-specific chat

- Ask questions about the active note/selection without silently retrieving unrelated notes.
- Support Ask, Explain, and Socratic interaction modes.
- Allow typed study actions such as summarizing/explaining a selection, drafting flashcards, and starting a quiz.
- Chat pre-prompts affect chat behavior only.

### General chat and retrieval

- Search across indexed note chunks with local embeddings.
- Answer cross-note questions using retrieved context and persist citations to supporting sources.
- Allow supplemental Markdown/TXT/PDF knowledge-base documents for general-chat retrieval without turning them into ordinary notes.
- Keep general RAG retrieval separate from note-specific side-chat context.

### Desktop distribution

- Linux distribution uses an AppImage.
- Windows distribution uses a Wails NSIS installer.
- Version tags publish user-facing GitHub Releases; normal merges to `main` are not releases.

## 2. Product invariants

- Local-first behavior is the default: users can create, study, review, organize, and export their material without a required cloud account.
- Markdown note bodies remain portable and user-owned.
- SQLite is app-managed state, not the primary user-editable document format.
- Native file/folder pickers are the normal import UX; users should not be required to type raw paths.
- Summaries and flashcards are editable artifacts.
- Quizzes are generated/retaken rather than manually edited as content.
- Note side chat stays note-scoped; general chat is the cross-note retrieval surface.
- AI-generated output never bypasses confirmation when an action would persist user-facing flashcards.
- Existing user content/history should be preserved during reconciliation and recovery whenever possible.

## 3. Expansion scope

These are not blockers for the current local study product and should not be implemented merely because older planning documents mentioned them:

- BYOK/cloud AI providers;
- bidirectional Obsidian sync;
- Notion or Google Drive integrations;
- OCR for image-only PDFs;
- note/topic-level spaced repetition beyond the current flashcard layer;
- advanced exam/analytics workflows;
- cross-device synchronization/collaboration;
- licensing/payments/commercial gating;
- premium TTS or other cloud-dependent media services.

When one of these becomes approved work, define its durable behavior here (and architecture in the technical contract) as part of the implementation PR.

## 4. Documentation and planning rule

- Current capabilities and developer commands belong in `README.md`.
- Durable product behavior belongs here or in `specs/business-rules/consolidated.md`.
- Durable architecture belongs in `specs/technical/consolidated.md`.
- Planned implementation belongs in GitHub Issues/PRs, not a new `PLAN.md`, phase tree, or executable wireframe.
- Historical rationale remains available in Git history and dated changelog records.
