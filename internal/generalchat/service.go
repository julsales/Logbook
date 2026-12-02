package generalchat

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"strings"
	"sync/atomic"
	"time"

	"logbook/internal/ai"
	"logbook/internal/rag"
	"logbook/internal/steer"
	"logbook/internal/workspace"
)

const (
	prepromptSettingKey = "chat.preprompt"
	noSourcesDocument   = "No indexed sources were retrieved for this question."
	requestTimeout      = 2 * time.Minute
	// At the minimum window (ai.MinContextTokens, 8192) the prompt must fit or
	// Ollama drops its start; larger windows scale history (limitsFor). At roughly 3.5 characters per token: system message with the
	// pre-prompt ~2,000 chars (~600 tokens), history up to historyBudgetRunes
	// (~2,300 tokens), retrieved notes ~6,400 chars (~1,800 tokens), which
	// leaves over 3,000 tokens for the latest message and the reply.
	//
	// historyMessages caps the earlier messages sent with a new one: the last
	// ten exchanges. With ten messages a name given in the second exchange
	// was forgotten by the eighth.
	historyMessages = 20
	// historyBudgetRunes caps the history's total size; the newest messages
	// are kept first.
	historyBudgetRunes = 8000
	// shortFollowUpRunes: a latest message shorter than this ("explica melhor
	// isso") is searched together with the previous user message, so the
	// follow-up retrieves the notes of the question it refers to.
	shortFollowUpRunes = 40
	// notesBudgetRunes caps the retrieved notes sent with one message: the
	// default eight chunks of up to rag.MaxChunkRunes plus their titles. Notes
	// are rebuilt for each send and never stored as history, so they never
	// count toward compaction; past the budget the lowest-ranked chunks are
	// dropped (and the last one cut) instead.
	notesBudgetRunes = rag.DefaultRetrieveLimit*rag.MaxChunkRunes + 400
)

type workspaceProvider interface {
	Current() (*workspace.Workspace, error)
}

type JobStarter interface {
	Start(operation, format string, run func(ctx context.Context, emit func(current, total int, label string)) (string, error)) (string, error)
}

type Service struct {
	workspaces workspaceProvider
	retriever  Retriever
	completer  Completer
	logger     *slog.Logger
	emit       func(event string, payload any)
	jobs       JobStarter
	running    atomic.Bool
	runs       steer.Registry
	// contextWindow returns the num_ctx the completer sends for a model, so
	// history can grow with it. nil means ai.MinContextTokens.
	contextWindow func(modelID string) int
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

func (s *Service) SetJobStarter(jobs JobStarter) {
	s.jobs = jobs
}

// SetContextWindow tells the service which context window each model gets.
func (s *Service) SetContextWindow(tokens func(modelID string) int) {
	s.contextWindow = tokens
}

func (s *Service) contextTokens(modelID string) int {
	if s.contextWindow == nil {
		return ai.MinContextTokens
	}
	return s.contextWindow(modelID)
}

func (s *Service) Send(ctx context.Context, modelID, mode, message string) (Message, error) {
	return s.send(ctx, "", modelID, mode, message, steer.Continuation{}, nil)
}

func (s *Service) failSend(jobID, message string, err error) (Message, error) {
	s.emitEvent(EventError, ErrorPayload{JobID: jobID, Message: message})
	return Message{}, err
}

func (s *Service) send(ctx context.Context, jobID, modelID, mode, message string, cont steer.Continuation, run *steer.Run) (Message, error) {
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
	prompt := trimmed
	if cont.Instruction != "" {
		prompt = cont.Instruction
	}
	system, ok := systemInstructions(mode)
	if !ok {
		return s.failSend(jobID, "general chat send failed", ErrUnknownMode)
	}
	if s.completer == nil {
		return s.failSend(jobID, "general chat send failed", fmt.Errorf("completer not configured"))
	}
	state, err := repo.conversation()
	if err != nil {
		return s.failSend(jobID, "general chat send failed", err)
	}

	if s.logger != nil {
		s.logger.Info("general chat send started", "model", modelID)
	}

	limits := limitsFor(s.contextTokens(modelID))
	summary := s.compact(ctx, repo, modelID, state, limits)
	if summary != state.summary {
		state, err = repo.conversation()
		if err != nil {
			return s.failSend(jobID, "general chat send failed", err)
		}
	}
	history, err := repo.recentTurns(state, limits.messages, limits.runes)
	if err != nil {
		return s.failSend(jobID, "general chat send failed", err)
	}

	hits, err := s.retrieveHits(ctx, retrievalQuery(trimmed, history))
	if err != nil {
		if s.logger != nil {
			s.logger.Error("general chat retrieve failed", "model", modelID, "err", err)
		}
		return s.failSend(jobID, "general chat retrieve failed", err)
	}
	hits = fitNotes(hits, notesBudgetRunes)

	reply, err := s.completer.Converse(ctx, modelID, ai.Conversation{
		History:     history,
		System:      system,
		Preferences: strings.TrimSpace(preprompt),
		Summary:     state.summary,
		Document:    cont.Document(buildDocument(hits)),
		Message:     prompt,
	}, run.OnDelta())
	if run.Steered() {
		ctx = context.WithoutCancel(ctx)
		reply, err = steer.Superseded(run.Partial()), nil
	}
	if err != nil {
		if s.logger != nil {
			s.logger.Error("general chat send failed", "model", modelID, "err", err)
		}
		return s.failSend(jobID, "general chat send failed", fmt.Errorf("general chat send: %w", err))
	}
	if err := ctx.Err(); err != nil {
		return s.failSend(jobID, "general chat send canceled", err)
	}

	citations := citationsFromHits(hits)
	assistant, err := repo.persistTurn(ctx, mode, trimmed, reply, citations)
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
			JobID:     jobID,
			Token:     token,
		})
	}
	s.emitEvent(EventDone, DonePayload{
		ThreadID:  assistant.ThreadID,
		MessageID: assistant.ID,
		JobID:     jobID,
	})
	return assistant, nil
}

func (s *Service) StartSend(ctx context.Context, modelID, mode, message string) (string, error) {
	return s.startSend(ctx, modelID, mode, message, steer.Continuation{})
}

func (s *Service) StartSteer(ctx context.Context, jobID, modelID, mode, message string) (string, error) {
	trimmed := strings.TrimSpace(message)
	if trimmed == "" {
		return "", ErrEmptyMessage
	}
	cont, _ := s.runs.Interrupt(jobID, trimmed)
	return s.startSend(ctx, modelID, mode, message, cont)
}

func (s *Service) startSend(ctx context.Context, modelID, mode, message string, cont steer.Continuation) (string, error) {
	if s.jobs == nil {
		return "", errors.New("general chat job starter is not configured")
	}
	if _, err := s.currentWorkspace(); err != nil {
		return "", err
	}
	if !s.running.CompareAndSwap(false, true) {
		return "", ErrSendInProgress
	}
	// Operations owns the lifetime so workspace close and app shutdown cancel the request.
	_ = ctx
	idCh := make(chan string, 1)
	id, err := s.jobs.Start("chat", "general", func(jobCtx context.Context, _ func(int, int, string)) (string, error) {
		// startSend always delivers the ID after registering the run.
		jobID := <-idCh
		defer s.runs.End(jobID)
		defer s.running.Store(false)
		run := s.runs.Get(jobID)
		timeoutCtx, cancelTimeout := context.WithTimeout(jobCtx, requestTimeout)
		defer cancelTimeout()
		requestCtx, cancel := run.Context(timeoutCtx)
		defer cancel()
		if err := jobCtx.Err(); err != nil {
			_, _ = s.failSend(jobID, "general chat send canceled", err)
			return "", errors.New("general chat send failed")
		}
		if _, err := s.send(requestCtx, jobID, modelID, mode, message, cont, run); err != nil {
			return "", errors.New("general chat send failed")
		}
		return "", nil
	})
	if err != nil {
		s.running.Store(false)
		return "", err
	}
	// Register before the ID reaches the UI so a steer cannot miss this run.
	s.runs.Begin(id, strings.TrimSpace(message))
	idCh <- id
	return id, nil
}

// NewConversation starts an empty conversation. Earlier conversations stay in
// the workspace but no longer show or reach the model.
func (s *Service) NewConversation() error {
	if s.running.Load() {
		return ErrSendInProgress
	}
	current, err := s.currentWorkspace()
	if err != nil {
		return err
	}
	return newRepository(current.DB()).createThread()
}

func (s *Service) ListMessages() ([]Message, error) {
	current, err := s.currentWorkspace()
	if err != nil {
		return nil, err
	}
	return newRepository(current.DB()).listMessages()
}

// retrievalQuery searches a short follow-up together with the previous user
// message; a longer message is searched on its own.
func retrievalQuery(message string, history []ai.Turn) string {
	if len([]rune(message)) >= shortFollowUpRunes {
		return message
	}
	for i := len(history) - 1; i >= 0; i-- {
		if history[i].Role == ai.RoleUser {
			return history[i].Content + "\n" + message
		}
	}
	return message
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

// fitNotes keeps the highest-ranked hits whose titles and text fit the budget,
// cutting the first one that does not fit; the rest are dropped.
func fitNotes(hits []rag.Hit, budget int) []rag.Hit {
	out := make([]rag.Hit, 0, len(hits))
	used := 0
	for _, hit := range hits {
		size := len([]rune(strings.TrimSpace(hit.Title))) + len([]rune(hit.Text)) + 2
		if used+size > budget {
			room := budget - used - len([]rune(strings.TrimSpace(hit.Title))) - 3
			if room > 0 {
				hit.Text = truncateRunes(hit.Text, room)
				out = append(out, hit)
			}
			break
		}
		used += size
		out = append(out, hit)
	}
	return out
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
