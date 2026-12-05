# Feature Contract — Notes and Files

## Workspaces and notes

- Users can create/open local workspaces and create, edit, save, recover, and delete notes.
- Note bodies remain editable Markdown files; app-managed metadata/state lives in SQLite.
- Tags and source metadata organize notes without replacing Markdown ownership.
- External file changes are reconciled without silently discarding user content.
- Selecting or creating a note collapses the notes list and moves focus into the editor. Closing the last note, or deleting the open note, opens the list again. Switching tabs does not by itself reopen it.

## Import

- Obsidian/Markdown folders use a native folder picker and are import-only; Logbook does not write back to the source vault.
- TXT/Markdown files use a native file picker and become editable notes.
- Selectable-text PDFs are supported. Image-only PDFs require future OCR support.
- Imported files/content are untrusted input and must pass path/content safety checks.
- First-run import may create or restore the default workspace.
- The first launch ever shows a welcome and a setup (workspace, notes, local AI, appearance); it never shows again, and later changes live in Settings ([0047](../../docs/decisions/0047-first-run-setup-shows-once.md)). With no workspace open after that, a small dialog offers to create or open one.

## Export

- Portable text/Markdown-oriented exports remain available for user-owned data.
- PDF export produces readable/shareable output without changing Markdown authority.
- Anki-compatible export includes real `.apkg` generation; compatibility paths may remain where useful.

## Recovery invariant

Failed writes, reconciliation, imports, exports, and workspace transitions must preserve existing user content/history whenever recovery is possible. Edit conflicts use last-write-wins with a user-visible recovery snapshot of displaced content.
