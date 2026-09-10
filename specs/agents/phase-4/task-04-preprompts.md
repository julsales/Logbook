# Phase 4 Task 04 — Chat-only pre-prompts

## Goal

User-defined instruction prefix for side chat only. Must not change summaries, flashcards, quizzes, or the fixed safety/system prompt used by those features.

## Behavior

- Store in existing `settings` under key `chat.preprompt`.
- `GetPreprompt() (string, error)` / `SetPreprompt(text string) error`.
- `chat.Service.Send` prepends the preprompt to the **chat user/style path only**, not to the untrusted document.
- `summaries.Generate`, `studyactions.*`, and quiz generation must not read this setting.

## Tests first

1. SetPreprompt then Send: Completer sees the preprompt in the chat instruction channel (not inside untrusted delimiters if you can observe the Completer input).
2. Generate summary after SetPreprompt: Completer document/path is unchanged vs empty preprompt (inject the same Completer into summaries; assert it does not receive the planted preprompt).
3. Empty preprompt is a no-op.
4. Logs omit preprompt text and note bodies.

No UI required; Settings wiring can wait for Task 07 if needed. Thin `app.go` Get/Set is OK.
