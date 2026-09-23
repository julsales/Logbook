package generalchat

import (
	"context"
	"fmt"
	"log/slog"
	"strings"

	"logbook/internal/ai"
	"logbook/internal/rag"
	"logbook/internal/workspace"

	"github.com/google/uuid"
)

const (
	prepromptSettingKey = "chat.preprompt"
	noSourcesDocument   = "No indexed sources were retrieved for this question."
)

type workspaceProvider interface {
	Current() (*workspace.Workspace, error)
}

type Service struct {
	workspaces workspaceProvider
	retriever  Retriever
	completer  Completer
	logger     *slog.Logger
	emit       func(event string, payload any)
}

func NewService(workspaces workspaceProvider, retriever Retriever, completer Completer, logger *slog.Logger) *Service {
	return &Service{
		workspaces: workspaces,
		retriever:  retriever,
		completer:  completer,
		logger:     logger,
	}
}

func (s *Service) SetEmit(emit func(event string, payload any)) {
	s.emit = emit
}

func (s *Service) Send(ctx context.Context, modelID, mode, message string) (Message, error) {
	return s.send(ctx, "", modelID, mode, message)
}

func (s *Service) failSend(jobID, message string, err error) (Message, error) {
	s.emitEvent(EventError, ErrorPayload{JobID: jobID, Message: message})
	return Message{}, err
}

func (s *Service) send(ctx context.Context, jobID, modelID, mode, message string) (Message, error) {
	if _, ok := stylePrefix(mode); !ok {
		if s.logger != nil {
			s.logger.Warn("general chat send rejected", "reason", "unknown mode")
		}
		return s.failSend(jobID, "general chat send failed", ErrUnknownMode)
	}

	if err := ai.ValidateModelID(modelID); err != nil {
		if s.logger != nil {
			s.logger.Warn("general chat send rejected", "reason", "unknown model")
		}
		return s.failSend(jobID, "general chat send failed", err)
	}

	trimmed := strings.TrimSpace(message)
	if trimmed == "" {
		if s.logger != nil {
			s.logger.Warn("general chat send rejected", "reason", "empty message")
		}
		return s.failSend(jobID, "general chat send failed", ErrEmptyMessage)
	}

	current, err := s.currentWorkspace()
	if err != nil {
		return s.failSend(jobID, "general chat send failed", err)
	}
	repo := newRepository(current.DB())

	preprompt, err := repo.getPreprompt()
	if err != nil {
		return s.failSend(jobID, "general chat send failed", err)
	}
	instructions, ok := buildInstructions(mode, trimmed, strings.TrimSpace(preprompt))
	if !ok {
		return s.failSend(jobID, "general chat send failed", ErrUnknownMode)
	}

	if s.logger != nil {
		s.logger.Info("general chat send started", "model", modelID)
	}

	hits, err := s.retrieveHits(ctx, trimmed)
	if err != nil {
		if s.logger != nil {
			s.logger.Error("general chat retrieve failed", "model", modelID, "err", err)
		}
		return s.failSend(jobID, "general chat retrieve failed", err)
	}

	document := buildDocument(hits)
	if s.completer == nil {
		return s.failSend(jobID, "general chat send failed", fmt.Errorf("completer not configured"))
	}
	reply, err := s.completer.Complete(ctx, modelID, instructions, document)
	if err != nil {
		if s.logger != nil {
			s.logger.Error("general chat send failed", "model", modelID, "err", err)
		}
		return s.failSend(jobID, "general chat send failed", fmt.Errorf("general chat send: %w", err))
	}

	citations := citationsFromHits(hits)
	assistant, err := repo.persistTurn(mode, trimmed, reply, citations)
	if err != nil {
		if s.logger != nil {
			s.logger.Error("general chat persist failed", "model", modelID)
		}
		return s.failSend(jobID, "general chat persist failed", err)
	}

	if s.logger != nil {
		s.logger.Info("general chat send finished", "model", modelID)
	}

	for _, token := range chunkReply(reply) {
		s.emitEvent(EventToken, TokenPayload{
			ThreadID:  assistant.ThreadID,
			MessageID: assistant.ID,
			Token:     token,
		})
	}
	s.emitEvent(EventDone, DonePayload{
		ThreadID:  assistant.ThreadID,
		MessageID: assistant.ID,
	})
	return assistant, nil
}

func (s *Service) StartSend(ctx context.Context, modelID, mode, message string) (string, error) {
	if _, err := s.currentWorkspace(); err != nil {
		return "", err
	}
	jobID := uuid.NewString()
	go func() {
		_, _ = s.send(ctx, jobID, modelID, mode, message)
	}()
	return jobID, nil
}

func (s *Service) ListMessages() ([]Message, error) {
	current, err := s.currentWorkspace()
	if err != nil {
		return nil, err
	}
	return newRepository(current.DB()).listMessages()
}

func (s *Service) retrieveHits(ctx context.Context, query string) ([]rag.Hit, error) {
	if s.retriever == nil {
		return nil, nil
	}
	return s.retriever.Retrieve(ctx, query, rag.DefaultRetrieveLimit)
}

func (s *Service) emitEvent(event string, payload any) {
	if s.emit != nil {
		s.emit(event, payload)
	}
	if s.logger != nil {
		s.logger.Info("general chat event", "event", event)
	}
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

func buildDocument(hits []rag.Hit) string {
	if len(hits) == 0 {
		return noSourcesDocument
	}
	var b strings.Builder
	for i, hit := range hits {
		if i > 0 {
			b.WriteString("\n\n")
		}
		title := strings.TrimSpace(hit.Title)
		if title != "" {
			b.WriteString(title)
			b.WriteString("\n")
		}
		b.WriteString(hit.Text)
	}
	return b.String()
}

func citationsFromHits(hits []rag.Hit) []Citation {
	if len(hits) == 0 {
		return nil
	}
	out := make([]Citation, 0, len(hits))
	for _, hit := range hits {
		out = append(out, Citation{
			SourceKind: hit.SourceKind,
			SourceID:   hit.SourceID,
			ChunkID:    hit.ChunkID,
			Title:      hit.Title,
		})
	}
	return out
}
