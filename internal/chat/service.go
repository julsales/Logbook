package chat

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"strconv"
	"strings"
	"sync"

	"logbook/internal/ai"
	"logbook/internal/chatmemory"
	"logbook/internal/flashcards"
	"logbook/internal/ml/socratic"
	"logbook/internal/notes"
	"logbook/internal/quizzes"
	"logbook/internal/steer"
	"logbook/internal/studyactions"
	"logbook/internal/studytools"
	"logbook/internal/workspace"
)

type workspaceProvider interface {
	Current() (*workspace.Workspace, error)
}

// JobStarter starts a workspace-tracked background job (implemented by app.Operations).
type JobStarter interface {
	Start(operation, format string, run func(ctx context.Context, emit func(current, total int, label string)) (string, error)) (string, error)
}

type Service struct {
	workspaces         workspaceProvider
	notes              *notes.Service
	completer          Completer
	studyactions       *studyactions.Service
	flashcards         *flashcards.Service
	quizzes            *quizzes.Service
	studyToolClient    StudyToolClient
	studyTools         *studytools.Service
	studyToolTransport StudyToolTransport
	logger             *slog.Logger
	emit               func(event string, payload any)
	jobs               JobStarter
	runs               steer.Registry
	// actions holds the study-tool job running for each note.
	actionsMu sync.Mutex
	actions   map[int64]string
	// contextWindow returns the num_ctx the completer sends for a model, so
	// history can grow with it. nil means ai.MinContextTokens.
	contextWindow func(modelID string) int
	// summaryModel returns which model compacts long chat history when a turn
	// runs on modelID (e.g. using the general chat model instead of a
	// fine-tuned Socratic model). nil uses modelID.
	summaryModel func(modelID string) string
}

func NewService(workspaces workspaceProvider, noteService *notes.Service, completer Completer, logger *slog.Logger) *Service {
	return &Service{
		workspaces:         workspaces,
		notes:              noteService,
		completer:          completer,
		logger:             logger,
		studyToolTransport: StudyToolTransportStructuredSchema,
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

// SetSummaryModel chooses which model compacts chat history for a turn on modelID.
func (s *Service) SetSummaryModel(fn func(modelID string) string) {
	s.summaryModel = fn
}

func (s *Service) summaryModelFor(modelID string) string {
	if s.summaryModel == nil {
		return modelID
	}
	return s.summaryModel(modelID)
}

func (s *Service) failSend(modelID string, noteID int64, jobID string, err error) (Message, error) {
	message := "chat send failed"
	if errors.Is(err, context.Canceled) || errors.Is(err, context.DeadlineExceeded) {
		message = "chat send canceled"
	}
	s.emitChatEvent(EventError, ErrorPayload{NoteID: noteID, JobID: jobID, Message: message}, modelID, noteID)
	return Message{}, err
}

func (s *Service) Send(ctx context.Context, noteID int64, modelID, mode, message, selection string) (Message, error) {
	return s.send(ctx, noteID, modelID, mode, message, selection, "", steer.Continuation{}, nil)
}

func (s *Service) send(ctx context.Context, noteID int64, modelID, mode, message, selection, jobID string, cont steer.Continuation, run *steer.Run) (Message, error) {
	if _, ok := stylePrefix(mode); !ok {
		if s.logger != nil {
			s.logger.Warn("chat send rejected", "reason", "unknown mode", "note_id", noteID)
		}
		return s.failSend(modelID, noteID, jobID, ErrUnknownMode)
	}

	if err := ai.ValidateModelID(modelID); err != nil {
		if s.logger != nil {
			s.logger.Warn("chat send rejected", "reason", "unknown model", "note_id", noteID)
		}
		return s.failSend(modelID, noteID, jobID, err)
	}

	trimmed := strings.TrimSpace(message)
	if trimmed == "" {
		if s.logger != nil {
			s.logger.Warn("chat send rejected", "reason", "empty message", "note_id", noteID)
		}
		return s.failSend(modelID, noteID, jobID, ErrEmptyMessage)
	}

	// Pin the open workspace before any Completer work so close/replace cannot
	// redirect persistence onto a different database.
	current, err := s.currentWorkspace()
	if err != nil {
		return s.failSend(modelID, noteID, jobID, err)
	}

	note, err := s.notes.Get(noteID)
	if err != nil {
		return s.failSend(modelID, noteID, jobID, err)
	}

	preprompt, err := s.GetPreprompt()
	if err != nil {
		return s.failSend(modelID, noteID, jobID, err)
	}

	prompt := trimmed
	if cont.Instruction != "" {
		prompt = cont.Instruction
	}
	system, ok := systemInstructions(mode)
	if !ok {
		return s.failSend(modelID, noteID, jobID, ErrUnknownMode)
	}

	chatCtx, err := Build(note, Selection{Text: selection})
	if err != nil {
		if s.logger != nil {
			s.logger.Warn("chat send rejected", "reason", "invalid selection", "note_id", noteID)
		}
		return s.failSend(modelID, noteID, jobID, err)
	}
	if s.completer == nil {
		return s.failSend(modelID, noteID, jobID, errors.New("completer not configured"))
	}

	if s.logger != nil {
		s.logger.Info("chat send started", "model", modelID, "note_id", noteID)
	}

	// The note or selection is rebuilt for each message and never stored, so
	// only this note's chat messages make up history and count toward
	// compaction.
	memory := chatmemory.Memory{Completer: s.completer, Logger: s.logger, Name: "chat"}
	recall, err := memory.Recall(ctx, noteThread{db: current.DB(), noteID: noteID}, s.summaryModelFor(modelID), s.contextTokens(modelID))
	if err != nil {
		return s.failSend(modelID, noteID, jobID, err)
	}

	reply, err := s.completer.Converse(ctx, modelID, ai.Conversation{
		History:       recall.History,
		System:        system,
		Preferences:   strings.TrimSpace(preprompt),
		Summary:       recall.Summary,
		Document:      cont.Document(chatCtx.Document),
		Message:       prompt,
		RepeatPenalty: socratic.RepeatPenaltyFor(modelID),
	}, run.OnDelta())
	if run.Steered() {
		reply, err = steer.Superseded(run.Partial()), nil
	}
	if err != nil {
		if s.logger != nil {
			s.logger.Error("chat send failed", "model", modelID, "note_id", noteID, "err", err)
		}
		return s.failSend(modelID, noteID, jobID, fmt.Errorf("chat send: %w", err))
	}
	if err := ctx.Err(); err != nil && !run.Steered() {
		return s.failSend(modelID, noteID, jobID, err)
	}

	repo := newRepository(current.DB())
	assistant, err := repo.persistExchange(current.DB(), noteID, mode, trimmed, reply)
	if err != nil {
		return s.failSend(modelID, noteID, jobID, err)
	}

	if s.logger != nil {
		s.logger.Info("chat send finished", "model", modelID, "note_id", noteID)
	}

	for _, token := range chunkReply(reply) {
		s.emitChatEvent(EventToken, TokenPayload{
			ThreadID:  assistant.ThreadID,
			MessageID: assistant.ID,
			NoteID:    noteID,
			JobID:     jobID,
			Token:     token,
		}, modelID, noteID)
	}

	s.emitChatEvent(EventDone, DonePayload{
		ThreadID:  assistant.ThreadID,
		MessageID: assistant.ID,
		NoteID:    noteID,
		JobID:     jobID,
	}, modelID, noteID)

	return assistant, nil
}

func (s *Service) StartSend(ctx context.Context, noteID int64, modelID, mode, message, selection string) (string, error) {
	return s.startSend(ctx, noteID, modelID, mode, message, selection, steer.Continuation{})
}

func (s *Service) StartSteer(ctx context.Context, noteID int64, jobID, modelID, mode, message, selection string) (string, error) {
	trimmed := strings.TrimSpace(message)
	if trimmed == "" {
		return "", ErrEmptyMessage
	}
	cont, _ := s.runs.Interrupt(jobID, trimmed)
	return s.startSend(ctx, noteID, modelID, mode, message, selection, cont)
}

func (s *Service) startSend(ctx context.Context, noteID int64, modelID, mode, message, selection string, cont steer.Continuation) (string, error) {
	if s.jobs == nil {
		return "", errors.New("chat job starter is not configured")
	}
	if _, err := s.currentWorkspace(); err != nil {
		return "", err
	}
	// Ignore the caller's ctx for lifetime: Operations owns cancel on workspace close.
	_ = ctx
	idCh := make(chan string, 1)
	id, err := s.jobs.Start("chat", "send", func(jobCtx context.Context, _ func(int, int, string)) (string, error) {
		// startSend always delivers the ID after registering the run.
		jobID := <-idCh
		defer s.runs.End(jobID)
		if err := jobCtx.Err(); err != nil {
			return "", errors.New("chat send failed")
		}
		run := s.runs.Get(jobID)
		runCtx, cancel := run.Context(jobCtx)
		defer cancel()
		_, err := s.send(runCtx, noteID, modelID, mode, message, selection, jobID, cont, run)
		if err != nil {
			// Keep operation:done free of completer/note text; chat:error already emitted.
			return "", errors.New("chat send failed")
		}
		return "", nil
	})
	if err != nil {
		return "", err
	}
	// Register before the ID reaches the UI so a steer cannot miss this run.
	s.runs.Begin(noteKey(noteID), id, strings.TrimSpace(message))
	idCh <- id
	return id, nil
}

// RunningReply returns the reply still being generated for noteID, or an
// empty Pending, so a chat opened again shows it and Stop can cancel it.
func (s *Service) RunningReply(noteID int64) steer.Pending {
	return s.runs.Pending(noteKey(noteID))
}

func noteKey(noteID int64) string {
	return strconv.FormatInt(noteID, 10)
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
