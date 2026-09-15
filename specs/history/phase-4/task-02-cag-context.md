# Phase 4 Task 02 — Active-note CAG context

## Goal

Build note-scoped chat context from the currently open note only. Selected-section actions use the highlighted span plus minimal surrounding context, not the whole note by default. Unrelated notes must never appear in the Completer document.

## Package

`internal/chat` (not `internal/phase4`). Depend on notes + workspace. Inject Completer later (Task 03); this task can ship a `ContextBuilder` without calling the LLM.

## Behavior

```go
func Build(note notes.Note, sel Selection) (Context, error)
```

- `Selection` carries optional editor rune offsets (`HasOffsets`, `Start`, `End`) so duplicate highlights resolve to the passage the user selected.
- If selection is non-empty after trim: document is selection plus a small surround from the note body (a few lines / ~400 chars on each side at most). Do not send the rest of the note.
- If selection text is missing from the note, or occurs more than once without offsets, return an error — do not treat unmatched/cross-note text as this note's context.
- If selection is empty: document is the full note body (still only this note).
- Wrap untrusted body/selection with the same delimiters as `internal/ai` ChatClient (`BEGIN_UNTRUSTED_DOCUMENT` / `END_UNTRUSTED_DOCUMENT`) OR return raw document for ChatClient to wrap — pick one and test it. Prefer returning the raw document and letting ChatClient wrap, matching summaries/studyactions.
- Never include another note's body.

## Tests first

1. Active-note chat context excludes a planted token from a second note.
2. Non-empty selection: Completer document contains the selection and does not contain a unique token from an unselected part of the same note (beyond the allowed surround window).
3. Empty selection: full note body is used.
4. Duplicate selection text without offsets is rejected as ambiguous; with offsets, the surround uses the selected occurrence.
5. Selection text absent from the note is rejected (no unmatched/cross-note fallback).
6. Logs omit note bodies.

No UI.
