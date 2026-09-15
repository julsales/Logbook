# Phase 3 Task 08 — AI panel UI

## Goal

Add a 340px AI drawer for summary + study actions, Ollama status on the titlebar, and a graceful disabled path when the runtime is not ready. UI must never block.

## UI

- Drawer width 340px on desktop (`specs/technical/consolidated.md`).
- Actions: summarize note, regenerate, edit summary, summarize selection, explain selection, draft flashcards.
- Disabled state copy when AI is not ready (no Ollama): clear message; rest of app still works.
- Titlebar green/red Ollama status (no emoji unless already used as semantic dots).
- Async: show progress from Wails events; do not freeze the editor.

## Request lifecycle

- AI generation bindings forward to the coordinator in `internal/app`; readiness checks, progress and request contexts do not live in the Wails shell.
- Each generation action is registered with workspace operations and has a two-minute total deadline, covering Ollama preflight, connection, generation and response reads.
- Closing the workspace or shutting down the app cancels active AI operations and waits for them before closing the workspace. New operations are rejected while draining.
- Preserve the existing result-returning bindings and `ai:progress` events (`started`, then `done` or `error`). Timeout/cancellation rejects the binding promise so the panel releases its busy state.
- Generic operation events must not contain raw completer errors, note text, prompts or model output. Cached summaries remain readable/editable without Ollama.

## Responsive check (required)

Verify at ~1280px and ~375px:

- Desktop: drawer sits beside the note without covering the whole editor.
- Narrow: drawer becomes overlay/sheet; note remains reachable (close control visible); text does not overflow; buttons wrap, no horizontal page scroll.

Use shared classes in `frontend/src/components/classes.ts` when styles repeat.

## Tests

Frontend component tests for disabled state, drawer open/close, and that study action buttons call the mocked bindings. No real Ollama.

Backend regression tests cover all four generation bindings on workspace close and app shutdown, total deadlines against stalled HTTP phases, terminal progress and event privacy. Frontend tests verify actions become enabled again after rejected requests.
