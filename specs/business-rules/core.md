# Business Rules — Core

## Data ownership

- Markdown files are authoritative for user-authored note body content.
- SQLite is authoritative for app-managed metadata/state such as stable IDs, tags, imports, flashcards, review history, AI caches/indexes, chat state, and settings.
- Core local study workflows do not require a cloud account or developer-hosted data service.
- User content/history must not be silently deleted or overwritten during reconciliation or recovery.

## File and import behavior

- Normal import/export uses native pickers rather than requiring raw filesystem paths from the user.
- Obsidian integration is import-only unless a newer durable decision explicitly changes it.
- Selectable-text PDF import/export is supported; OCR for image-only PDFs is deferred.
- Imported PDFs/source documents are treated as untrusted and copied/processed within managed boundaries rather than mutating the original source.
- Edit conflicts use last-write-wins with user notification and a recovery snapshot of displaced content.

## Artifact ownership

- Notes remain editable Markdown.
- Summaries are editable artifacts.
- Flashcards are editable records.
- Quizzes are saved artifacts of a note, edited item by item like flashcards, not Markdown documents.
