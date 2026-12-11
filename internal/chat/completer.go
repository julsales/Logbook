package chat

import (
	"context"
	"encoding/json"

	"logbook/internal/ai"
)

// Completer generates replies from earlier turns, trusted instructions, the
// untrusted note text and the user's current message. It streams deltas to
// onDelta when it is set.
type Completer interface {
	Converse(ctx context.Context, modelID string, conv ai.Conversation, onDelta func(string)) (string, error)
}

// ChatClientAdapter wraps ai.ChatClient for production wiring.
type ChatClientAdapter struct {
	Client *ai.ChatClient
}

func (a ChatClientAdapter) Complete(ctx context.Context, modelID, instructions, document string) (string, error) {
	return a.Client.CompleteWithInstructions(ctx, modelID, instructions, document)
}

// CompleteSchema is Complete with the reply constrained to a JSON schema.
func (a ChatClientAdapter) CompleteSchema(ctx context.Context, modelID, instructions, document string, schema json.RawMessage) (string, error) {
	return a.Client.CompleteConversation(ctx, modelID, ai.Conversation{Instructions: instructions, Document: document, Format: schema}, nil)
}

func (a ChatClientAdapter) CompleteStream(ctx context.Context, modelID, instructions, document string, onDelta func(string)) (string, error) {
	return a.Client.CompleteStream(ctx, modelID, instructions, document, onDelta)
}

func (a ChatClientAdapter) Converse(ctx context.Context, modelID string, conv ai.Conversation, onDelta func(string)) (string, error) {
	return a.Client.CompleteConversation(ctx, modelID, conv, onDelta)
}
