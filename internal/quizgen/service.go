package quizgen

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"strings"
	"time"
	"unicode/utf8"

	"logbook/internal/ai"
	"logbook/internal/notes"
	"logbook/internal/quizzes"
	"logbook/internal/workspace"
)

const (
	// EventGenerationDone carries GenerationDone: a draft ready to preview.
	EventGenerationDone = "quiz:generation:done"
	// EventGenerationError carries GenerationError.
	EventGenerationError = "quiz:generation:error"

	DefaultMultipleChoice = 5
	DefaultTyped          = 3

	generationTimeout = 4 * time.Minute
	// maxDocumentBytes keeps the note under the structured request limit.
	maxDocumentBytes = 48 * 1024
)

var (
	ErrENEMModelMissing = errors.New("download the ENEM model in Settings → AI and Chat first")
	ErrNoJobs           = errors.New("background jobs are not available")
	ErrEmptyNote        = errors.New("this note has no text to quiz on")
)

// Request starts one generation. Zero counts ask for the defaults; an ENEM
// quiz is always multiple choice and ignores the counts.
type Request struct {
	NoteID         int64        `json:"noteId"`
	ModelID        string       `json:"modelId"`
	Kind           quizzes.Kind `json:"kind"`
	MultipleChoice int          `json:"multipleChoice"`
	Typed          int          `json:"typed"`
	// Selection is text selected in the note; when set, a general quiz asks
	// about it instead of the whole note.
	Selection string `json:"selection,omitempty"`
}

// Status tells the UI which quiz kinds can be generated now.
type Status struct {
	ENEMAvailable bool `json:"enemAvailable"`
	// ENEMMessage says what to do while ENEM is unavailable.
	ENEMMessage string `json:"enemMessage,omitempty"`
}

type GenerationDone struct {
	JobID  string               `json:"jobId"`
	NoteID int64                `json:"noteId"`
	Kind   quizzes.Kind         `json:"kind"`
	Draft  quizzes.DraftPreview `json:"draft"`
	// Rejected counts returned questions dropped by validation.
	Rejected int `json:"rejected"`
}

type GenerationError struct {
	JobID   string       `json:"jobId"`
	NoteID  int64        `json:"noteId"`
	Kind    quizzes.Kind `json:"kind"`
	Message string       `json:"message"`
}

type JobStarter interface {
	Start(operation string, format string, run func(ctx context.Context, emit func(current, total int, label string)) (string, error)) (string, error)
}

// ENEMQuizzes generates ENEM quizzes with the ENEM sibling-question generator
// (internal/ml/enemstudy), which emits the same events.
type ENEMQuizzes interface {
	QuizAvailable() bool
	StartQuizGeneration(noteID int64, modelID string) (string, error)
}

type noteReader interface {
	Get(id int64) (notes.Note, error)
}

type workspaceProvider interface {
	Current() (*workspace.Workspace, error)
}

type Service struct {
	workspaces workspaceProvider
	notes      noteReader
	quizzes    *quizzes.Service
	generator  Generator
	jobs       JobStarter
	enem       ENEMQuizzes
	emit       func(event string, payload any)
	logger     *slog.Logger
}

func NewService(workspaces workspaceProvider, noteService noteReader, quizService *quizzes.Service, client Completer, logger *slog.Logger) *Service {
	return &Service{workspaces: workspaces, notes: noteService, quizzes: quizService, generator: Generator{Client: client}, logger: logger}
}

func (s *Service) SetJobStarter(jobs JobStarter)                { s.jobs = jobs }
func (s *Service) SetEmit(emit func(event string, payload any)) { s.emit = emit }
func (s *Service) SetENEM(enem ENEMQuizzes)                     { s.enem = enem }

func (s *Service) Status() Status {
	if s.enem != nil && s.enem.QuizAvailable() {
		return Status{ENEMAvailable: true}
	}
	return Status{ENEMMessage: ErrENEMModelMissing.Error()}
}

// StartGeneration validates req and generates a draft in a background job.
// The result arrives through EventGenerationDone or EventGenerationError.
func (s *Service) StartGeneration(req Request) (string, error) {
	if err := ai.ValidateModelID(req.ModelID); err != nil {
		return "", err
	}
	switch req.Kind {
	case quizzes.KindENEM:
		if s.enem == nil || !s.enem.QuizAvailable() {
			return "", ErrENEMModelMissing
		}
		return s.enem.StartQuizGeneration(req.NoteID, req.ModelID)
	case quizzes.KindGeneral, "":
	default:
		return "", fmt.Errorf("unknown quiz kind %q", req.Kind)
	}
	counts, err := countsFor(req)
	if err != nil {
		return "", err
	}
	if s.jobs == nil {
		return "", ErrNoJobs
	}
	current, err := s.workspaces.Current()
	if err != nil || current == nil {
		return "", errors.New("workspace not open")
	}
	note, err := s.notes.Get(req.NoteID)
	if err != nil {
		return "", err
	}
	source := strings.TrimSpace(req.Selection)
	if source == "" {
		source = strings.TrimSpace(note.BodyMarkdown)
	}
	document := truncateBytes(source, maxDocumentBytes)
	if document == "" {
		return "", ErrEmptyNote
	}
	idCh := make(chan string, 1)
	jobID, err := s.jobs.Start("quiz", "generate", func(ctx context.Context, emit func(int, int, string)) (string, error) {
		var id string
		select {
		case id = <-idCh:
		case <-ctx.Done():
			return "", ctx.Err()
		}
		emit(0, 1, "generating quiz")
		runCtx, cancel := context.WithTimeout(ctx, generationTimeout)
		defer cancel()
		result, err := s.generator.Generate(runCtx, req.ModelID, document, counts)
		var preview quizzes.DraftPreview
		if err == nil {
			preview, err = s.quizzes.CreateDraftOn(current.DB(), note.ID, draftTitle(note.Title), quizzes.KindGeneral, result.Items)
		}
		emit(1, 1, "generating quiz")
		if err != nil {
			s.log("quiz generation failed", "note_id", note.ID, "model", req.ModelID, "rejected", result.Rejected, "failed_calls", result.FailedCalls)
			s.emitEvent(EventGenerationError, GenerationError{JobID: id, NoteID: note.ID, Kind: quizzes.KindGeneral, Message: PublicMessage(err)})
			return "", err
		}
		rejected := result.Rejected + len(result.Items) - len(preview.Items)
		s.log("quiz generation finished", "note_id", note.ID, "model", req.ModelID, "items", len(preview.Items), "rejected", rejected, "failed_calls", result.FailedCalls)
		s.emitEvent(EventGenerationDone, GenerationDone{JobID: id, NoteID: note.ID, Kind: quizzes.KindGeneral, Draft: preview, Rejected: rejected})
		return fmt.Sprintf("%d questions", len(preview.Items)), nil
	})
	if err != nil {
		return "", err
	}
	idCh <- jobID
	return jobID, nil
}

func countsFor(req Request) (Counts, error) {
	counts := Counts{MultipleChoice: req.MultipleChoice, Typed: req.Typed}
	if counts.MultipleChoice == 0 && counts.Typed == 0 {
		return Counts{MultipleChoice: DefaultMultipleChoice, Typed: DefaultTyped}, nil
	}
	if counts.MultipleChoice < 0 || counts.Typed < 0 || counts.MultipleChoice > MaxItemsPerType || counts.Typed > MaxItemsPerType {
		return Counts{}, fmt.Errorf("ask for 0 to %d questions of each type", MaxItemsPerType)
	}
	return counts, nil
}

// draftTitle names a generated quiz after its note.
func draftTitle(noteTitle string) string {
	title := strings.TrimSpace(noteTitle)
	if title == "" {
		return "Quiz"
	}
	if utf8.RuneCountInString(title) > quizzes.MaxTitleRunes {
		title = string([]rune(title)[:quizzes.MaxTitleRunes])
	}
	return title
}

// PublicMessage keeps model and provider details out of the UI event.
func PublicMessage(err error) string {
	switch {
	case errors.Is(err, ErrNoValidItems):
		return "The model returned no usable questions. Try again or choose another model."
	case errors.Is(err, context.Canceled):
		return "canceled"
	case errors.Is(err, context.DeadlineExceeded):
		return "Quiz generation took too long. Try again or choose a smaller model."
	default:
		return "Quiz generation failed"
	}
}

func truncateBytes(value string, max int) string {
	if len(value) <= max {
		return value
	}
	cut := max
	for cut > 0 && !utf8.RuneStart(value[cut]) {
		cut--
	}
	return value[:cut]
}

func (s *Service) emitEvent(event string, payload any) {
	if s.emit != nil {
		s.emit(event, payload)
	}
}

func (s *Service) log(msg string, args ...any) {
	if s.logger != nil {
		s.logger.Info(msg, args...)
	}
}
