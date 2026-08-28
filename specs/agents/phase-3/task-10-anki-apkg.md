# Phase 3 Task 10 — Anki .apkg export

## Goal

Replace TSV-only Anki compatibility with a real `.apkg` (zip of `collection.anki2` + `media` + `meta`) generated from the note's flashcards. Keep TSV if already present; `.apkg` is the Phase 3 deliverable.

## Behavior

- `ExportAnkiApkg(noteID, destPath)` writes only to the chosen destination.
- Cards from `flashcards` for that note; fallback to title/body if empty (same as TSV).
- Do not execute AI output as a path.
- Logs omit card fronts/backs.

## Tests first

1. Export creates a zip containing expected Anki files.
2. Flashcard fronts/backs appear in the SQLite collection.
3. Reject dest path traversal.
4. Empty cards fallback does not panic.

No UI required beyond existing export entry if already wired; if wiring a new format, keep `app.go` thin.
