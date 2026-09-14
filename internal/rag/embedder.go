package rag

import "context"

// Embedder turns chunk texts into vectors for a validated model id.
type Embedder interface {
	Embed(ctx context.Context, modelID string, texts []string) ([][]float32, error)
}
