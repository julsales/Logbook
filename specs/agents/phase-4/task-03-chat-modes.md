# Phase 4 Task 03 — Ask / Explain / Socratic

## Goal

Side-chat `Send` that answers from the Task 02 context. Modes change reply style only, not retrieval scope.

## API

```go
func (s *Service) Send(ctx, noteID int64, modelID, mode, message, selection string) (Message, error)
```

- `mode` is `ask` | `explain` | `socratic`. Unknown mode errors; Completer not called.
- Completer injected; `ValidateModelID`; untrusted document via ChatClient delimiters.
- Persist user + assistant messages on the note's `chat_threads` / `chat_messages`.
- Ask: direct answer. Explain: teaching-style. Socratic: one question at a time (system/style prefix only; still grounded in the note).
- Hostile note text must not override the system/style instructions (rely on ChatClient delimiters; test with a planted "ignore previous instructions" body).

## Tests first

1. Ask send persists user and assistant rows for that note's thread.
2. Explain and Socratic pass different style prefixes to Completer but the same document for the same selection.
3. Unknown mode: no Completer call.
4. Second note's body token never reaches Completer.
5. Log redaction (no message body, note body, or assistant text).

No UI.
