package summaries

import "context"

// Completer generates summary markdown from trusted instructions and a full
// note body (untrusted).
type Completer interface {
	Complete(ctx context.Context, modelID, instructions, document string) (string, error)
}

// Summary is a cached note summary stored in SQLite.
type Summary struct {
	NoteID     int64
	Markdown   string
	SourceHash string
	UpdatedAt  string
	Stale      bool
}
