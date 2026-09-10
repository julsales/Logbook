# Phase 4 Task 07 — Side chat UI

## Goal

Note-specific side chat in the AI drawer, matching `wireframe/index.html` (`Ask AI about this note`). Ask / Explain / Socratic mode switcher, message list, input, streaming tokens, study-action confirm for flashcards. UI must never block.

## UI

- Reuse or sit beside the 340px AI panel from Phase 3. Wireframe: drawer titled "Ask AI about this note", empty state, input + Send.
- Mode control: Ask / Explain / Socratic (not separate pages).
- Stream assistant tokens into the last bubble via `chat:token` events.
- Flashcard draft: show preview and Confirm / Dismiss before `flashcards` rows exist.
- Disabled copy when Ollama is not ready (same as Task 08 Phase 3).
- Render assistant markdown sanitized (`MarkdownView`). Never raw HTML.

## Responsive check (required)

Verify at ~1280px and ~375px:

- Desktop: drawer 340px from the right; editor remains visible.
- Narrow: overlay/sheet; close control visible; input and mode buttons wrap; no horizontal page scroll.

Use shared classes in `frontend/src/components/classes.ts`.

## Tests

Frontend tests: disabled state, send calls mocked binding, mode switch, confirm flashcards calls Confirm (not CreateFlashcard before confirm). No real Ollama.
