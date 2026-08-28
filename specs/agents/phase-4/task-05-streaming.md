# Phase 4 Task 05 — Chat streaming events

## Goal

Chat generation must not block the UI. Stream tokens through Wails events.

## Behavior

- `Send` (or `SendStream`) emits `chat:token` events with `{threadId, messageId, token}` and a terminal `chat:done` / `chat:error`.
- Completer may stay request/response in this task if you split the assistant text into chunks for events; prefer a streaming Completer interface if ChatClient can grow a `CompleteStream` without breaking summaries.
- UI never waits on a blocking Go return for the full answer if you expose StartChat that returns a job id (same pattern as import ops). Either pattern is OK if tests prove events fire before the full method returns, or that a Start-style API returns immediately.

## Tests first

1. Send/start emits at least one `chat:token` event and a `chat:done`.
2. Error path emits `chat:error` and does not leave a half-written assistant message without an error status (or rolls back).
3. Logs omit token text.

No full UI; app.go may grow thin event helpers.
