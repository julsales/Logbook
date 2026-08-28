package rag

import (
	"fmt"
	"log/slog"
	"strings"

	"logbook/internal/notes"
	"logbook/internal/workspace"
)

type workspaceProvider interface {
	Current() (*workspace.Workspace, error)
}

type Service struct {
	workspaces workspaceProvider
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
