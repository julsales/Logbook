package summaries

import "context"

// Completer generates summary markdown from trusted instructions and a full
// note body (untrusted).
type Completer interface {
	Complete(ctx context.Context, modelID, instructions, document string) (string, error)
}

const (
	ScopeNote      = "note"
	ScopeSelection = "selection"
)

// Summary is a saved summary of a note or a selected passage, stored in SQLite.
type Summary struct {
	ID         int64
	NoteID     int64
	Scope      string
	Markdown   string
	SourceHash string
	CreatedAt  string
	UpdatedAt  string
	Stale      bool
}
