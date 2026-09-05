# Phase 3 Task 07 — Note-scoped study actions

## Goal

Note-scoped AI actions that reuse the Phase 2 flashcard schema and the summaries/cache tables: summarize selection, explain selection, draft flashcards (not persisted until a later UI confirm — this task may persist drafts as `ai_study_artifacts` with kind `flashcard_draft`, not as `flashcards` rows).

## Actions

```go
func (s *Service) SummarizeSelection(ctx, noteID, modelID, selection string) (Artifact, error)
func (s *Service) ExplainSelection(ctx, noteID, modelID, selection string) (Artifact, error)
func (s *Service) DraftFlashcards(ctx, noteID, modelID, selectionOrBody string) (Artifact, error)
```

- Selection actions use the provided selection text only, not the whole note, unless selection is empty (then error).
- Persist to `ai_study_artifacts` with kinds `selection_summary`, `explain`, `flashcard_draft`.
- Do **not** insert into `flashcards` in this task.
- Completer injected; ValidateModelID; delimiters via ChatClient.
- Logs omit bodies and raw completer errors, including on failure.

## Tests first

1. SummarizeSelection sends only the selection to Completer, not the rest of the note.
2. Empty selection rejected.
3. DraftFlashcards writes artifact kind flashcard_draft, flashcards table unchanged.
4. Unknown model: no Completer call.
5. Log redaction, including completer failures without raw error content.

No UI.
