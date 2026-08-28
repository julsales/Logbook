package generalchat

import (
	"context"

	"logbook/internal/rag"
)

// Completer generates replies from trusted instructions and untrusted retrieved text.
type Completer interface {
	Complete(ctx context.Context, modelID, instructions, document string) (string, error)
}

// Retriever returns cited chunks for a general-chat query.
type Retriever interface {
	Retrieve(ctx context.Context, query string, limit int) ([]rag.Hit, error)
}
