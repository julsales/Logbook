package rag

import (
	"context"
	"fmt"
	"log/slog"
	"strings"
	"sync"

	"logbook/internal/ai"
	"logbook/internal/notes"
	"logbook/internal/workspace"
)

type workspaceProvider interface {
	Current() (*workspace.Workspace, error)
}

type Service struct {
	workspaces workspaceProvider
	embedder   Embedder
	notes      NoteSource
	logger     *slog.Logger
	syncMu     sync.Mutex
}

func NewService(workspaces workspaceProvider, logger *slog.Logger) *Service {
	return &Service{
		workspaces: workspaces,
		logger:     logger,
	}
}

func (s *Service) SetEmbedder(embedder Embedder) {
	s.embedder = embedder
}

func (s *Service) IndexNote(note notes.Note) error {
	current, err := s.currentWorkspace()
	if err != nil {
		return err
	}

	if s.logger != nil {
		s.logger.Info("rag index started", "note_id", note.ID)
	}

	chunks := Chunk(strings.TrimSpace(note.BodyMarkdown))
	if err := newRepository(current.DB()).replaceNoteChunks(note.ID, note.ContentHash, chunks); err != nil {
		return err
	}

	if s.logger != nil {
		s.logger.Info("rag index finished", "note_id", note.ID)
	}

	return nil
}

func (s *Service) EmbedNote(ctx context.Context, noteID int64) error {
	return s.embedSource(ctx, SourceKindNote, noteID)
}

func (s *Service) RemoveNote(noteID int64) error {
	current, err := s.currentWorkspace()
	if err != nil {
		return err
	}
	if s.logger != nil {
		s.logger.Info("rag remove started", "note_id", noteID)
	}
	if err := newRepository(current.DB()).deleteSource(SourceKindNote, noteID); err != nil {
		return err
	}
	if s.logger != nil {
		s.logger.Info("rag remove finished", "note_id", noteID)
	}
	return nil
}

func (s *Service) IndexKB(id int64, title, text, sourceHash string) error {
	current, err := s.currentWorkspace()
	if err != nil {
		return err
	}
	if s.logger != nil {
		s.logger.Info("rag kb index started", "source_id", id)
	}
	chunks := Chunk(strings.TrimSpace(text))
	if err := newRepository(current.DB()).replaceSourceChunks(SourceKindKB, id, sourceHash, chunks); err != nil {
		return err
	}
	if s.logger != nil {
		s.logger.Info("rag kb index finished", "source_id", id)
	}
	return nil
}

func (s *Service) EmbedKB(ctx context.Context, id int64) error {
	return s.embedSource(ctx, SourceKindKB, id)
}

func (s *Service) RemoveKB(id int64) error {
	current, err := s.currentWorkspace()
	if err != nil {
		return err
	}
	if s.logger != nil {
		s.logger.Info("rag kb remove started", "source_id", id)
	}
	if err := newRepository(current.DB()).deleteSource(SourceKindKB, id); err != nil {
		return err
	}
	if s.logger != nil {
		s.logger.Info("rag kb remove finished", "source_id", id)
	}
	return nil
}

func (s *Service) embedSource(ctx context.Context, sourceKind string, sourceID int64) error {
	if err := ctx.Err(); err != nil {
		return err
	}
	if err := ai.ValidateModelID(ai.EmbedModel); err != nil {
		return err
	}
	if s.embedder == nil {
		return fmt.Errorf("embedder not configured")
	}

	current, err := s.currentWorkspace()
	if err != nil {
		return err
	}
	repo := newRepository(current.DB())

	if s.logger != nil {
		s.logger.Info("rag embed started", "source_kind", sourceKind, "source_id", sourceID, "model", ai.EmbedModel)
	}

	pending, err := repo.sourceChunksMissingEmbedding(sourceKind, sourceID, IndexModelKey)
	if err != nil {
		return err
	}
	if len(pending) == 0 {
		if s.logger != nil {
			s.logger.Info("rag embed finished", "source_kind", sourceKind, "source_id", sourceID, "model", ai.EmbedModel)
		}
		return nil
	}

	texts := make([]string, len(pending))
	for i, chunk := range pending {
		texts[i] = documentPrefix + chunk.Text
	}
	vectors, err := s.embedder.Embed(ctx, ai.EmbedModel, texts)
	if err != nil {
		return fmt.Errorf("embed chunks: %w", err)
	}
	if len(vectors) != len(pending) {
		return fmt.Errorf("embedder returned %d vectors, want %d", len(vectors), len(pending))
	}
	for i, chunk := range pending {
		if err := repo.upsertEmbedding(chunk.ID, IndexModelKey, vectors[i]); err != nil {
			return err
		}
	}
	if s.logger != nil {
		s.logger.Info("rag embed finished", "source_kind", sourceKind, "source_id", sourceID, "model", ai.EmbedModel)
	}
	return nil
}

func (s *Service) currentWorkspace() (*workspace.Workspace, error) {
	current, err := s.workspaces.Current()
	if err != nil {
		return nil, err
	}
	if current == nil {
		return nil, fmt.Errorf("workspace not open")
	}
	return current, nil
}
