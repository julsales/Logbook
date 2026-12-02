package generalchat

import (
	"context"

	"logbook/internal/ai"
	"logbook/internal/rag"
)

// Completer generates replies from earlier turns, trusted instructions,
// untrusted retrieved text and the user's current message. It streams deltas
// to onDelta when it is set.
type Completer interface {
	Converse(ctx context.Context, modelID string, conv ai.Conversation, onDelta func(string)) (string, error)
}

// Retriever returns cited chunks for a general-chat query.
type Retriever interface {
	Retrieve(ctx context.Context, query string, limit int) ([]rag.Hit, error)
}
