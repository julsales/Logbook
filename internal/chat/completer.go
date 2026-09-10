package chat

import (
	"context"

	"logbook/internal/ai"
)

// Completer generates chat replies from trusted instructions and untrusted document text.
type Completer interface {
	Complete(ctx context.Context, modelID, instructions, document string) (string, error)
}

// ChatClientAdapter wraps ai.ChatClient for production wiring.
type ChatClientAdapter struct {
	Client *ai.ChatClient
}

func (a ChatClientAdapter) Complete(ctx context.Context, modelID, instructions, document string) (string, error) {
	return a.Client.CompleteWithInstructions(ctx, modelID, instructions, document)
}
