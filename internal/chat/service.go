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
	return s.send(ctx, noteID, modelID, mode, message, selection, "")
}

func (s *Service) failSend(modelID string, noteID int64, jobID, message string, err error) (Message, error) {
	s.emitChatEvent(EventError, ErrorPayload{NoteID: noteID, JobID: jobID, Message: message}, modelID, noteID)
	return Message{}, err
}

func (s *Service) send(ctx context.Context, noteID int64, modelID, mode, message, selection, jobID string) (Message, error) {
	if _, ok := stylePrefix(mode); !ok {
		if s.logger != nil {
			s.logger.Warn("chat send rejected", "reason", "unknown mode", "note_id", noteID)
		}
		return s.failSend(modelID, noteID, jobID, "chat send failed", ErrUnknownMode)
	}

	if err := ai.ValidateModelID(modelID); err != nil {
		if s.logger != nil {
			s.logger.Warn("chat send rejected", "reason", "unknown model", "note_id", noteID)
		}
		return s.failSend(modelID, noteID, jobID, "chat send failed", err)
	}

	trimmed := strings.TrimSpace(message)
	if trimmed == "" {
		if s.logger != nil {
			s.logger.Warn("chat send rejected", "reason", "empty message", "note_id", noteID)
		}
		return s.failSend(modelID, noteID, jobID, "chat send failed", ErrEmptyMessage)
	}

	note, err := s.notes.Get(noteID)
	if err != nil {
		return s.failSend(modelID, noteID, jobID, "chat send failed", err)
	}

	preprompt, err := s.GetPreprompt()
	if err != nil {
		return s.failSend(modelID, noteID, jobID, "chat send failed", err)
	}

	instructions, ok := buildInstructionsWithPreprompt(mode, trimmed, preprompt)
	if !ok {
		return s.failSend(modelID, noteID, jobID, "chat send failed", ErrUnknownMode)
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
		return s.failSend(modelID, noteID, jobID, "chat send failed", fmt.Errorf("chat send: %w", err))
	}

	current, err := s.currentWorkspace()
	if err != nil {
		return s.failSend(modelID, noteID, jobID, "chat send failed", err)
	}

	repo := newRepository(current.DB())
	threadID, err := repo.getOrCreateThread(noteID)
	if err != nil {
		return s.failSend(modelID, noteID, jobID, "chat send failed", err)
	}

	if _, err := repo.insertMessage(threadID, "user", mode, trimmed); err != nil {
		return s.failSend(modelID, noteID, jobID, "chat send failed", err)
	}

	assistant, err := repo.insertMessage(threadID, "assistant", mode, reply)
	if err != nil {
		return s.failSend(modelID, noteID, jobID, "chat send failed", err)
	}

	if s.logger != nil {
		s.logger.Info("chat send finished", "model", modelID, "note_id", noteID)
	}

	for _, token := range chunkReply(reply) {
		s.emitChatEvent(EventToken, TokenPayload{
			ThreadID:  threadID,
			MessageID: assistant.ID,
			NoteID:    noteID,
			JobID:     jobID,
			Token:     token,
		}, modelID, noteID)
	}

	s.emitChatEvent(EventDone, DonePayload{
		ThreadID:  threadID,
		MessageID: assistant.ID,
		NoteID:    noteID,
		JobID:     jobID,
	}, modelID, noteID)

	return assistant, nil
}

func (s *Service) StartSend(ctx context.Context, noteID int64, modelID, mode, message, selection string) (string, error) {
	if _, err := s.currentWorkspace(); err != nil {
		return "", err
	}
	jobID := uuid.NewString()
	go func() {
		_, _ = s.send(ctx, noteID, modelID, mode, message, selection, jobID)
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
