package chat

import (
	"context"
	"fmt"
	"log/slog"
	"strings"

	"logbook/internal/ai"
	"logbook/internal/flashcards"
	"logbook/internal/notes"
	"logbook/internal/quizzes"
	"logbook/internal/studyactions"
	"logbook/internal/workspace"

	"github.com/google/uuid"
)

type workspaceProvider interface {
	Current() (*workspace.Workspace, error)
}

type Service struct {
	workspaces   workspaceProvider
	notes        *notes.Service
	completer    Completer
	studyactions *studyactions.Service
	flashcards   *flashcards.Service
	quizzes      *quizzes.Service
	logger       *slog.Logger
	emit         func(event string, payload any)
}

func NewService(workspaces workspaceProvider, noteService *notes.Service, completer Completer, logger *slog.Logger) *Service {
	return &Service{
		workspaces: workspaces,
		notes:      noteService,
		completer:  completer,
		logger:     logger,
	}
}

func (s *Service) SetEmit(emit func(event string, payload any)) {
	s.emit = emit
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

	preprompt, err := s.GetPreprompt()
	if err != nil {
		return Message{}, err
	}

	instructions, ok := buildInstructionsWithPreprompt(mode, trimmed, preprompt)
	if !ok {
		return Message{}, ErrUnknownMode
	}

	chatCtx := Build(note, selection)

	if s.logger != nil {
		s.logger.Info("chat send started", "model", modelID, "note_id", noteID)
	}

	reply, err := s.completer.Complete(ctx, modelID, instructions, chatCtx.Document)
	if err != nil {
		if s.logger != nil {
			s.logger.Error("chat send failed", "model", modelID, "note_id", noteID, "err", err)
		}
		s.emitChatEvent(EventError, ErrorPayload{Message: "chat send failed"}, modelID, noteID)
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

	for _, token := range chunkReply(reply) {
		s.emitChatEvent(EventToken, TokenPayload{
			ThreadID:  threadID,
			MessageID: assistant.ID,
			Token:     token,
		}, modelID, noteID)
	}

	s.emitChatEvent(EventDone, DonePayload{
		ThreadID:  threadID,
		MessageID: assistant.ID,
	}, modelID, noteID)

	return assistant, nil
}

func (s *Service) StartSend(ctx context.Context, noteID int64, modelID, mode, message, selection string) (string, error) {
	if _, err := s.currentWorkspace(); err != nil {
		return "", err
	}
	jobID := uuid.NewString()
	go func() {
		_, _ = s.Send(ctx, noteID, modelID, mode, message, selection)
	}()
	return jobID, nil
}

func (s *Service) ListMessages(noteID int64) ([]Message, error) {
	current, err := s.currentWorkspace()
	if err != nil {
		return nil, err
	}
	return newRepository(current.DB()).listMessages(noteID)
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

func (s *Service) resolvedChatModel() string {
	fallback := ai.RecommendForHost().ChatModel
	current, err := s.currentWorkspace()
	if err != nil {
		return fallback
	}
	stored, err := ai.LoadSelectedChatModel(current.DB())
	if err != nil {
		return fallback
	}
	return ai.ResolveChatModel(stored, ai.ProbeHardware())
}
