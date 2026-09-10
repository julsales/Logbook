package chat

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
	notes      *notes.Service
	completer  Completer
	logger     *slog.Logger
}

func NewService(workspaces workspaceProvider, noteService *notes.Service, completer Completer, logger *slog.Logger) *Service {
	return &Service{
		workspaces: workspaces,
		notes:      noteService,
		completer:  completer,
		logger:     logger,
	}
}

func (s *Service) Send(ctx context.Context, noteID int64, modelID, mode, message, selection string) (Message, error) {
	if _, ok := stylePrefix(mode); !ok {
		if s.logger != nil {
			s.logger.Warn("chat send rejected", "reason", "unknown mode", "note_id", noteID)
		}
		return Message{}, ErrUnknownMode
	}

	if err := ai.ValidateModelID(modelID); err != nil {
		if s.logger != nil {
			s.logger.Warn("chat send rejected", "reason", "unknown model", "note_id", noteID)
		}
		return Message{}, err
	}

	trimmed := strings.TrimSpace(message)
	if trimmed == "" {
		if s.logger != nil {
			s.logger.Warn("chat send rejected", "reason", "empty message", "note_id", noteID)
		}
		return Message{}, ErrEmptyMessage
	}

	note, err := s.notes.Get(noteID)
	if err != nil {
		return Message{}, err
	}

	instructions, ok := buildInstructions(mode, trimmed)
	if !ok {
		return Message{}, ErrUnknownMode
	}

	chatCtx, err := Build(note, Selection{Text: selection})
	if err != nil {
		if s.logger != nil {
			s.logger.Warn("chat send rejected", "reason", "invalid selection", "note_id", noteID)
		}
		return Message{}, err
	}

	if s.logger != nil {
		s.logger.Info("chat send started", "model", modelID, "note_id", noteID)
	}

	reply, err := s.completer.Complete(ctx, modelID, instructions, chatCtx.Document)
	if err != nil {
		if s.logger != nil {
			s.logger.Error("chat send failed", "model", modelID, "note_id", noteID, "err", err)
		}
		return Message{}, fmt.Errorf("chat send: %w", err)
	}

	current, err := s.currentWorkspace()
	if err != nil {
		return Message{}, err
	}

	repo := newRepository(current.DB())
	threadID, err := repo.getOrCreateThread(noteID)
	if err != nil {
		return Message{}, err
	}

	if _, err := repo.insertMessage(threadID, "user", mode, trimmed); err != nil {
		return Message{}, err
	}

	assistant, err := repo.insertMessage(threadID, "assistant", mode, reply)
	if err != nil {
		return Message{}, err
	}

	if s.logger != nil {
		s.logger.Info("chat send finished", "model", modelID, "note_id", noteID)
	}

	return assistant, nil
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
