package sourcedocs

import (
	"context"
	"fmt"
)

// KBIndexer indexes supplemental source documents for general-chat RAG.
type KBIndexer interface {
	IndexKB(id int64, title, text, sourceHash string) error
	EmbedKB(ctx context.Context, id int64) error
	RemoveKB(id int64) error
}

func (s *Service) SetKBIndexer(indexer KBIndexer) {
	s.kbIndexer = indexer
}

func (s *Service) IndexForRAG(ctx context.Context, id int64) error {
	if s.kbIndexer == nil {
		return fmt.Errorf("kb indexer is not configured")
	}
	doc, err := s.Get(id)
	if err != nil {
		return err
	}
	text, err := s.Text(ctx, id)
	if err != nil {
		return err
	}
	if err := s.kbIndexer.IndexKB(doc.ID, doc.Title, text, doc.ContentHash); err != nil {
		return err
	}
	if err := s.kbIndexer.EmbedKB(ctx, doc.ID); err != nil {
		_ = s.kbIndexer.RemoveKB(doc.ID)
		return err
	}
	return nil
}
