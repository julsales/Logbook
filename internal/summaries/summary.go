package summaries

import "context"

// Completer generates summary markdown from a full note body.
type Completer interface {
	Complete(ctx context.Context, modelID, document string) (string, error)
}

// Summary is a cached note summary stored in SQLite.
type Summary struct {
	NoteID     int64
	Markdown   string
	SourceHash string
	UpdatedAt  string
	Stale      bool
}
