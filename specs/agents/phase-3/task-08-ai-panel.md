# Phase 3 Task 08 — AI panel UI

## Goal

Add a 340px AI drawer for summary + study actions, Ollama status on the titlebar, and a graceful disabled path when the runtime is not ready. UI must never block.

## UI

- Drawer width 340px on desktop (`specs/technical/consolidated.md`).
- Actions: summarize note, regenerate, edit summary, summarize selection, explain selection, draft flashcards.
- Disabled state copy when AI is not ready (no Ollama): clear message; rest of app still works.
- Titlebar green/red Ollama status (no emoji unless already used as semantic dots).
- Async: show progress from Wails events; do not freeze the editor.

## Responsive check (required)

Verify at ~1280px and ~375px:

- Desktop: drawer sits beside the note without covering the whole editor.
- Narrow: drawer becomes overlay/sheet; note remains reachable (close control visible); text does not overflow; buttons wrap, no horizontal page scroll.

Use shared classes in `frontend/src/components/classes.ts` when styles repeat.

## Tests

Frontend component tests for disabled state, drawer open/close, and that study action buttons call the mocked bindings. No real Ollama.
