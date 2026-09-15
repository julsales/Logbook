package studyactions

import "context"

const (
	KindSelectionSummary = "selection_summary"
	KindExplain          = "explain"
	KindFlashcardDraft   = "flashcard_draft"
)

// Completer generates study-action markdown from trusted instructions and
// untrusted document text.
type Completer interface {
	Complete(ctx context.Context, modelID, instructions, document string) (string, error)
}

// Artifact is a cached AI study action stored in SQLite.
type Artifact struct {
	ID         int64
	NoteID     int64
	Kind       string
	Markdown   string
	SourceHash string
	CreatedAt  string
	UpdatedAt  string
}
