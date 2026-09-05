# Phase 3 Task 06 — Note summaries cache

## Goal

Generate, cache, and hand-edit note summaries in SQLite `note_summaries`. Regenerate only on demand. If the cached `source_hash` still matches the note `content_hash`, `Get` must not call the LLM.

## Package

`internal/summaries` (not `internal/phase3`). Depend on notes + workspace. Inject an LLM completer; do not spawn Ollama here.

```go
type Completer interface {
    Complete(ctx context.Context, modelID, document string) (string, error)
}

type Summary struct {
    NoteID     int64
    Markdown   string
    SourceHash string
    UpdatedAt  string
    Stale      bool // true when note content_hash != source_hash
}

func (s *Service) Get(noteID int64) (Summary, error) // empty markdown if none
func (s *Service) Generate(ctx context.Context, noteID int64, modelID string) (Summary, error)
func (s *Service) Update(noteID int64, markdown string) (Summary, error)
```

`Generate` uses `Completer.Complete` with the **full note body** (untrusted). Persist markdown + note content hash. `Update` edits markdown only; do not change `source_hash`. `Get` sets `Stale` when hashes differ; it must not auto-call Completer.

`ValidateModelID` before Generate.

Logs: no note bodies, prompts, model text, or raw completer errors (including on failure).

## Tests first (dbtest workspace)

1. Generate saves markdown and source_hash from the note.
2. Second Generate with unchanged note still may call LLM (on-demand), but Get after first Generate does not call Completer.
3. After note body change, Get returns Stale=true and still does not call Completer.
4. Update edits markdown without regenerating.
5. Unknown model rejected, Completer not called.
6. Logs omit planted note body and assistant output, including when the completer fails.

Use a fake Completer in tests. No Wails UI in this PR.
