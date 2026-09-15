# Phase 4 Task 06 — Chat-triggered study actions

## Goal

From side chat, users can request summarize selection, explain selection, draft flashcards, and start quiz. Flashcards require explicit confirmation before inserting `flashcards` rows. Quizzes may launch generated practice without creating hand-edited note content.

## Behavior

Typed actions, not freeform side effects:

```go
func (s *Service) ProposeAction(ctx, noteID, kind, selection string) (Proposal, error)
func (s *Service) StartProposeAction(ctx, noteID, kind, selection string) (jobID string, error)
func (s *Service) ConfirmFlashcards(ctx, noteID, proposalID) error
```

- `ProposeAction` is the synchronous worker used by tests and by the tracked job.
- The Wails binding (`ProposeChatAction`) calls `StartProposeAction` and returns a job id immediately, matching `StartChat`. Results arrive on `chat:action:done` / `chat:action:error`. Study-action Completers are request/response (not token-streamed).

- `kind`: `summarize_selection` | `explain_selection` | `draft_flashcards` | `start_quiz`
- Summarize/explain reuse `internal/studyactions` (artifacts only).
- Draft flashcards: persist a proposal / `flashcard_draft` artifact; `ConfirmFlashcards` is the only path that inserts `flashcards`.
- Start quiz: call `quizzes.Start` (or return a handle for the UI to call existing `StartQuiz`).
- Selection empty: summarize/explain error; draft may use full note body (same as AI panel).

## Tests first

1. Draft flashcards does not insert `flashcards` until Confirm.
2. Confirm inserts cards from the proposal.
3. Summarize selection calls studyactions with selection only.
4. Hostile action text in the note is not executed as a path.
5. Logs omit bodies.
6. `StartProposeAction` returns a job id before the study Completer finishes; results arrive on `chat:action:done` / `chat:action:error`.

No UI besides what Task 07 will add.
