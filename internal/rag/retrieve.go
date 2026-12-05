package rag

import (
	"context"
	"fmt"
	"sort"
	"strings"

	"logbook/internal/ai"
	"logbook/internal/embedding"
)

const (
	DefaultRetrieveLimit = 8
	MaxRetrieveLimit     = 20
)

// Hit is a cited retrieved chunk for general chat RAG.
type Hit struct {
	// EvaluationKey is populated only by EvaluationCorpus; live retrieval uses
	// ChunkID to associate results with that frozen inventory.
	EvaluationKey string
	ChunkID       int64
	SourceKind    string
	SourceID      int64
	Title         string
	Text          string
	Score         float64
}

func clampRetrieveLimit(limit int) int {
	if limit <= 0 {
		return DefaultRetrieveLimit
	}
	if limit > MaxRetrieveLimit {
		return MaxRetrieveLimit
	}
	return limit
}

func (s *Service) Retrieve(ctx context.Context, query string, limit int) ([]Hit, error) {
	return s.retrieve(ctx, query, clampRetrieveLimit(limit))
}

// RetrieveRanking reuses production scoring without the UI result cap.
func (s *Service) RetrieveRanking(ctx context.Context, query string) ([]Hit, error) {
	return s.retrieve(ctx, query, 0)
}

func (s *Service) retrieve(ctx context.Context, query string, limit int) ([]Hit, error) {
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	if strings.TrimSpace(query) == "" {
		return nil, nil
	}
	if err := ai.ValidateModelID(ai.EmbedModel); err != nil {
		return nil, err
	}
	if s.embedder == nil {
		return nil, fmt.Errorf("embedder not configured")
	}

	current, err := s.currentWorkspace()
	if err != nil {
		return nil, err
	}
	repo := newRepository(current.DB())

	if s.logger != nil {
		s.logger.Info("rag retrieve started", "model", ai.EmbedModel)
	}

	vectors, err := s.embedder.Embed(ctx, ai.EmbedModel, []string{queryPrefix + strings.TrimSpace(query)})
	if err != nil {
		return nil, fmt.Errorf("embed query: %w", err)
	}
	if len(vectors) == 0 {
		return nil, fmt.Errorf("embed query: empty result")
	}

	chunks, err := repo.listEmbeddedChunks(IndexModelKey)
	if err != nil {
		return nil, err
	}

	var hits []Hit
	for _, chunk := range chunks {
		score := embedding.Cosine(vectors[0], chunk.Vector)
		if score <= 0 {
			continue
		}
		hits = append(hits, Hit{
			ChunkID:    chunk.ChunkID,
			SourceKind: chunk.SourceKind,
			SourceID:   chunk.SourceID,
			Title:      repo.sourceTitle(chunk.SourceKind, chunk.SourceID),
			Text:       chunk.Text,
			Score:      score,
		})
	}

	sort.SliceStable(hits, func(i, j int) bool {
		if hits[i].Score == hits[j].Score {
			return hits[i].ChunkID < hits[j].ChunkID
		}
		return hits[i].Score > hits[j].Score
	})
	if limit > 0 && len(hits) > limit {
		hits = hits[:limit]
	}

	if s.logger != nil {
		s.logger.Info("rag retrieve finished", "model", ai.EmbedModel, "hit_count", len(hits))
	}
	if hits == nil {
		return []Hit{}, nil
	}
	return hits, nil
}
