package rag

import "logbook/internal/ai"

// EvaluationCorpus returns the indexed embedding corpus for annotation and
// fingerprinting. It performs no model calls and never logs source text.
func (s *Service) EvaluationCorpus() ([]Hit, error) {
	current, err := s.currentWorkspace()
	if err != nil {
		return nil, err
	}
	repo := newRepository(current.DB())
	chunks, err := repo.listEmbeddedChunks(ai.EmbedModel)
	if err != nil {
		return nil, err
	}
	hits := make([]Hit, 0, len(chunks))
	for _, c := range chunks {
		hits = append(hits, Hit{ChunkID: c.ChunkID, SourceKind: c.SourceKind, SourceID: c.SourceID, Title: repo.sourceTitle(c.SourceKind, c.SourceID), Text: c.Text})
	}
	return hits, nil
}
