package rag

import (
	"context"
	"fmt"
	"log/slog"
	"strings"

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
	logger     *slog.Logger
}

func NewService(workspaces workspaceProvider, logger *slog.Logger) *Service {
	return &Service{
		workspaces: workspaces,
		logger:     logger,
	}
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
		s.logger.Info("rag embed started", "note_id", noteID, "model", ai.EmbedModel)
	}

	pending, err := repo.noteChunksMissingEmbedding(noteID, ai.EmbedModel)
	if err != nil {
		return err
	}
	if len(pending) == 0 {
		if s.logger != nil {
			s.logger.Info("rag embed finished", "note_id", noteID, "model", ai.EmbedModel)
		}
		return nil
	}

	texts := make([]string, len(pending))
	for i, chunk := range pending {
		texts[i] = chunk.Text
	}
	vectors, err := s.embedder.Embed(ctx, ai.EmbedModel, texts)
	if err != nil {
		return fmt.Errorf("embed chunks: %w", err)
	}
	if len(vectors) != len(pending) {
		return fmt.Errorf("embedder returned %d vectors, want %d", len(vectors), len(pending))
	}

	for i, chunk := range pending {
		if err := repo.upsertEmbedding(chunk.ID, ai.EmbedModel, vectors[i]); err != nil {
			return err
		}
	}

	if s.logger != nil {
		s.logger.Info("rag embed finished", "note_id", noteID, "model", ai.EmbedModel)
	}
	return nil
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
