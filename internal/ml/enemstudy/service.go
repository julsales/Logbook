// Package enemstudy serves ENEM-derived questions to the study surfaces of the
// app (ML track Front A, RF05 and RF07 in specs/features/ml-track.md): for an
// open note it retrieves related ENEM questions, derives new ones with the
// selected local model in a background job, runs them through the RF06 filter,
// and then offers the survivors as a quiz source and, after the user confirms,
// as FSRS-reviewed flashcards tagged with their ENEM area.
package enemstudy

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"log/slog"
	"strings"
	"unicode/utf8"

	"logbook/internal/ai"
	"logbook/internal/flashcards"
	"logbook/internal/ml/derived"
	"logbook/internal/ml/enem"
	"logbook/internal/notes"
	"logbook/internal/quizzes"
	"logbook/internal/workspace"
)

const (
	// baseQuestionsPerNote bounds how many ENEM questions one generation derives from.
	baseQuestionsPerNote = 4
	// quizSize is the most derived questions one quiz attempt serves.
	quizSize = 10
	// queryRunes bounds the note text sent to the embedding model.
	queryRunes = 2000

	EventGenerationDone  = "enem:generation:done"
	EventGenerationError = "enem:generation:error"
	EventImportDone      = "enem:import:done"
)

var (
	ErrNoDataset   = errors.New("no ENEM questions imported yet")
	ErrNoQuestions = errors.New("no ENEM questions generated for this note yet")
	ErrNoJobs      = errors.New("background jobs are not available")
)

// Dataset is the slice of enem.Service this package uses.
type Dataset interface {
	Retrieve(ctx context.Context, query string, limit int, filter enem.Filter) ([]enem.Hit, error)
	ImportDir(dir string) (enem.ImportResult, error)
	EmbedMissing(ctx context.Context) (int, error)
	Counts() ([]enem.AreaCount, error)
}

// JobStarter starts a workspace-tracked background job (app.Operations).
type JobStarter interface {
	Start(operation string, format string, run func(ctx context.Context, emit func(current, total int, label string)) (string, error)) (string, error)
}

type workspaceProvider interface {
	Current() (*workspace.Workspace, error)
}

// Status tells the UI whether the dataset is available.
type Status struct {
	Questions int `json:"questions"`
}

// GenerationDone is the payload of EventGenerationDone.
type GenerationDone struct {
	JobID    string `json:"jobId"`
	NoteID   int64  `json:"noteId"`
	Stored   int    `json:"stored"`
	Rejected int    `json:"rejected"`
	Failed   int    `json:"failed"`
}

// GenerationError is the payload of EventGenerationError.
type GenerationError struct {
	JobID   string `json:"jobId"`
	NoteID  int64  `json:"noteId"`
	Message string `json:"message"`
}

type Service struct {
	workspaces workspaceProvider
	notes      *notes.Service
	dataset    Dataset
	generator  derived.Generator
	filter     Filter
	flashcards *flashcards.Service
	quizzes    *quizzes.Service
	jobs       JobStarter
	emit       func(event string, payload any)
	logger     *slog.Logger
}

func NewService(workspaces workspaceProvider, noteService *notes.Service, dataset Dataset, generator derived.Generator, filter Filter, cards *flashcards.Service, quizService *quizzes.Service, logger *slog.Logger) *Service {
	if filter == nil {
		filter = Unfiltered{}
	}
	return &Service{workspaces: workspaces, notes: noteService, dataset: dataset, generator: generator, filter: filter, flashcards: cards, quizzes: quizService, logger: logger}
}

func (s *Service) SetJobStarter(jobs JobStarter)                { s.jobs = jobs }
func (s *Service) SetEmit(emit func(event string, payload any)) { s.emit = emit }

// DatasetStatus counts the stored ENEM questions.
func (s *Service) DatasetStatus() (Status, error) {
	counts, err := s.dataset.Counts()
	if err != nil {
		return Status{}, err
	}
	var status Status
	for _, c := range counts {
		status.Questions += c.Count
	}
	return status, nil
}

// StartImport imports the maritaca-ai/enem JSONL files in dir and embeds them
// in a background job. dir must come from the native folder picker.
func (s *Service) StartImport(dir string) (string, error) {
	if s.jobs == nil {
		return "", ErrNoJobs
	}
	if strings.TrimSpace(dir) == "" {
		return "", errors.New("dataset folder is required")
	}
	return s.jobs.Start("enem", "import", func(ctx context.Context, emit func(int, int, string)) (string, error) {
		return s.importAndEmbed(ctx, dir, 0, 2, emit)
	})
}

// Downloader fetches the ENEM dataset into a folder (enem.Downloader).
type Downloader interface {
	Download(ctx context.Context, dir string, progress func(done, total int)) error
}

// StartDownload installs the ENEM pack: it downloads the dataset into dir,
// then imports and embeds it like StartImport, all in one background job.
// dir is an app-managed folder, never one typed by the user.
func (s *Service) StartDownload(downloader Downloader, dir string) (string, error) {
	if s.jobs == nil {
		return "", ErrNoJobs
	}
	if downloader == nil || strings.TrimSpace(dir) == "" {
		return "", errors.New("ENEM pack folder is required")
	}
	return s.jobs.Start("enem", "download", func(ctx context.Context, emit func(int, int, string)) (string, error) {
		emit(0, 3, "downloading ENEM questions")
		if err := downloader.Download(ctx, dir, nil); err != nil {
			return "", err
		}
		return s.importAndEmbed(ctx, dir, 1, 3, emit)
	})
}

// importAndEmbed runs the import and embedding steps, reported as steps
// first and first+1 of total.
func (s *Service) importAndEmbed(ctx context.Context, dir string, first, total int, emit func(int, int, string)) (string, error) {
	emit(first, total, "importing ENEM questions")
	result, err := s.dataset.ImportDir(dir)
	if err != nil {
		return "", err
	}
	emit(first+1, total, "embedding ENEM questions")
	embedded, err := s.dataset.EmbedMissing(ctx)
	if err != nil {
		return "", err
	}
	s.emitEvent(EventImportDone, Status{Questions: result.Questions})
	return fmt.Sprintf("%d questions, %d embedded", result.Questions, embedded), nil
}

// StartGeneration derives questions for noteID with modelID in a background
// job. Results arrive through EventGenerationDone / EventGenerationError.
func (s *Service) StartGeneration(noteID int64, modelID string) (string, error) {
	if s.jobs == nil {
		return "", ErrNoJobs
	}
	if err := ai.ValidateModelID(modelID); err != nil {
		return "", err
	}
	current, err := s.currentWorkspace()
	if err != nil {
		return "", err
	}
	note, err := s.notes.Get(noteID)
	if err != nil {
		return "", err
	}
	status, err := s.DatasetStatus()
	if err != nil {
		return "", err
	}
	if status.Questions == 0 {
		return "", ErrNoDataset
	}
	db := current.DB()
	idCh := make(chan string, 1)
	jobID, err := s.jobs.Start("enem", "derive", func(ctx context.Context, emit func(int, int, string)) (string, error) {
		var id string
		select {
		case id = <-idCh:
		case <-ctx.Done():
			return "", ctx.Err()
		}
		done, err := s.generate(ctx, db, note, modelID, emit)
		if err != nil {
			s.emitEvent(EventGenerationError, GenerationError{JobID: id, NoteID: noteID, Message: publicMessage(err)})
			return "", err
		}
		done.JobID = id
		s.emitEvent(EventGenerationDone, done)
		return fmt.Sprintf("%d questions", done.Stored), nil
	})
	if err != nil {
		return "", err
	}
	idCh <- jobID
	return jobID, nil
}

func (s *Service) generate(ctx context.Context, db *sql.DB, note notes.Note, modelID string, emit func(int, int, string)) (GenerationDone, error) {
	var done GenerationDone
	done.NoteID = note.ID
	hits, err := s.dataset.Retrieve(ctx, truncateRunes(note.BodyMarkdown, queryRunes), baseQuestionsPerNote, enem.Filter{})
	if err != nil {
		return done, err
	}
	if len(hits) == 0 {
		return done, ErrNoDataset
	}
	for i, hit := range hits {
		emit(i, len(hits), "deriving ENEM questions")
		generation, err := s.generator.Generate(ctx, hit.Question, "app", modelID)
		if err != nil {
			return done, err
		}
		if !generation.FormatValid {
			done.Failed++
			continue
		}
		verdicts, err := s.filter.Check(ctx, hit.Question, generation.Pairs)
		if err != nil {
			return done, err
		}
		if len(verdicts) != len(generation.Pairs) {
			return done, fmt.Errorf("filter returned %d verdicts for %d pairs", len(verdicts), len(generation.Pairs))
		}
		rows := make([]DerivedQuestion, 0, len(generation.Pairs))
		for j, pair := range generation.Pairs {
			row := DerivedQuestion{Area: string(hit.Question.Area), Model: modelID, Question: pair.Question, Answer: pair.Answer, FilterDecision: verdicts[j].Decision, FilterModel: verdicts[j].Model}
			if verdicts[j].Decision != DecisionUnfiltered {
				p := verdicts[j].PInvalid
				row.PInvalid = &p
			}
			if verdicts[j].Decision == DecisionRejected {
				done.Rejected++
			} else {
				done.Stored++
			}
			rows = append(rows, row)
		}
		if err := storeForBase(db, note.ID, hit.Question.ID, rows); err != nil {
			return done, err
		}
	}
	emit(len(hits), len(hits), "deriving ENEM questions")
	if done.Stored == 0 {
		return done, errors.New("the model produced no usable ENEM questions")
	}
	s.log("enem generation finished", "stored", done.Stored, "rejected", done.Rejected, "failed", done.Failed)
	return done, nil
}

func storeForBase(db *sql.DB, noteID int64, baseID string, rows []DerivedQuestion) error {
	tx, err := db.Begin()
	if err != nil {
		return fmt.Errorf("begin derived questions transaction: %w", err)
	}
	defer tx.Rollback()
	if err := replaceForBase(tx, noteID, baseID, rows); err != nil {
		return err
	}
	return tx.Commit()
}

// ListUsable returns the note's derived questions that may reach the quiz and
// the flashcard proposal (approved or unfiltered), newest first.
func (s *Service) ListUsable(noteID int64) ([]DerivedQuestion, error) {
	current, err := s.currentWorkspace()
	if err != nil {
		return nil, err
	}
	return listUsable(current.DB(), noteID)
}

// StartQuiz starts a quiz attempt from the note's usable derived questions.
// It never reads flashcards.
func (s *Service) StartQuiz(noteID int64) (quizzes.StartResult, error) {
	current, err := s.currentWorkspace()
	if err != nil {
		return quizzes.StartResult{}, err
	}
	questions, err := listUsable(current.DB(), noteID)
	if err != nil {
		return quizzes.StartResult{}, err
	}
	if len(questions) == 0 {
		return quizzes.StartResult{}, ErrNoQuestions
	}
	if len(questions) > quizSize {
		questions = questions[:quizSize]
	}
	drafts := make([]quizzes.QuestionDraft, len(questions))
	for i, q := range questions {
		drafts[i] = quizzes.QuestionDraft{Prompt: q.Question, Answer: q.Answer, Area: q.Area}
	}
	return s.quizzes.StartFromQuestionsThenOn(current.DB(), noteID, drafts, nil)
}

// ConfirmFlashcards turns the chosen derived questions into flashcards after
// the user confirmed. Ids that are rejected, already converted, or belong to
// another note are skipped, so confirming twice never duplicates cards.
func (s *Service) ConfirmFlashcards(noteID int64, ids []int64) ([]flashcards.Flashcard, error) {
	current, err := s.currentWorkspace()
	if err != nil {
		return nil, err
	}
	pending, err := listPending(current.DB(), noteID, ids)
	if err != nil {
		return nil, err
	}
	if len(pending) == 0 {
		return []flashcards.Flashcard{}, nil
	}
	drafts := make([]flashcards.CardDraft, len(pending))
	for i, q := range pending {
		drafts[i] = flashcards.CardDraft{Front: q.Question, Back: q.Answer, ENEMArea: q.Area, ENEMBaseQuestionID: q.BaseQuestionID}
	}
	return s.flashcards.CreateManyThenCardsOn(current.DB(), noteID, drafts, func(tx *sql.Tx, cards []flashcards.Flashcard) error {
		for i, card := range cards {
			if err := linkFlashcard(tx, pending[i].ID, card.ID); err != nil {
				return err
			}
		}
		return nil
	})
}

func (s *Service) currentWorkspace() (*workspace.Workspace, error) {
	current, err := s.workspaces.Current()
	if err != nil {
		return nil, fmt.Errorf("current workspace: %w", err)
	}
	if current == nil {
		return nil, errors.New("workspace not open")
	}
	return current, nil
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

// publicMessage keeps model/provider error details out of the UI event.
func publicMessage(err error) string {
	switch {
	case errors.Is(err, ErrNoDataset):
		return ErrNoDataset.Error()
	case errors.Is(err, context.Canceled):
		return "canceled"
	default:
		return "ENEM question generation failed"
	}
}

func truncateRunes(value string, max int) string {
	if utf8.RuneCountInString(value) <= max {
		return value
	}
	return string([]rune(value)[:max])
}
