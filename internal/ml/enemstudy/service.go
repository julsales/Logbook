// Package enemstudy serves ENEM-derived questions to the study surfaces of the
// app (ML track Front A, RF05 and RF07 in Logbook-ML docs/specs/ml-track.md): for an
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
	"net/http"
	"unicode/utf8"

	"logbook/internal/ai"
	"logbook/internal/flashcards"
	"logbook/internal/ml/derived"
	"logbook/internal/ml/enem"
	"logbook/internal/ml/enemmodel"
	"logbook/internal/ml/judge"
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
	// EventModelInstalled carries the new Status once the ENEM model is ready.
	EventModelInstalled = "enem:model:installed"
)

var (
	ErrNoDataset   = errors.New("no ENEM questions imported yet")
	ErrNoModel     = errors.New("download the ENEM model in Settings → AI and Chat first")
	ErrNoQuestions = errors.New("no ENEM questions generated for this note yet")
	ErrNoJobs      = errors.New("background jobs are not available")
)

// Dataset is the slice of enem.Service this package uses.
type Dataset interface {
	Retrieve(ctx context.Context, query string, limit int, filter enem.Filter) ([]enem.Hit, error)
	ImportQuestions(questions []enem.Question) (int, error)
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

// Model is the downloadable ENEM predictive model (*enemmodel.Store).
type Model interface {
	Installed() bool
	Load() (enemmodel.Bundle, error)
	Download(ctx context.Context, client *http.Client, release enemmodel.Release) error
	Remove() error
}

// Status tells the UI whether the ENEM model can be downloaded and is installed.
// Every ENEM surface stays hidden until Installed.
type Status struct {
	Published  bool   `json:"published"`
	Installed  bool   `json:"installed"`
	Questions  int    `json:"questions"`
	Classifier string `json:"classifier"`
}

// GenerationDone is the payload of EventGenerationDone.
type GenerationDone struct {
	JobID    string `json:"jobId"`
	NoteID   int64  `json:"noteId"`
	Stored   int    `json:"stored"`
	Rejected int    `json:"rejected"`
	Failed   int    `json:"failed"`
	// Originals counts base questions served as they are, because no
	// candidate passed.
	Originals int `json:"originals"`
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
	model      Model
	release    enemmodel.Release
	emit       func(event string, payload any)
	logger     *slog.Logger
	judging    Judging
}

func NewService(workspaces workspaceProvider, noteService *notes.Service, dataset Dataset, generator derived.Generator, filter Filter, cards *flashcards.Service, quizService *quizzes.Service, logger *slog.Logger) *Service {
	if filter == nil {
		filter = Unfiltered{}
	}
	return &Service{workspaces: workspaces, notes: noteService, dataset: dataset, generator: generator, filter: filter, flashcards: cards, quizzes: quizService, logger: logger}
}

func (s *Service) SetJobStarter(jobs JobStarter)                { s.jobs = jobs }
func (s *Service) SetEmit(emit func(event string, payload any)) { s.emit = emit }

// SetModel connects the downloadable ENEM model and the release it comes from.
func (s *Service) SetModel(model Model, release enemmodel.Release) {
	s.model = model
	s.release = release
}

// ModelStatus reports whether the ENEM model is published and installed.
func (s *Service) ModelStatus() (Status, error) {
	status := Status{Published: s.release.Available()}
	if s.model == nil || !s.model.Installed() {
		return status, nil
	}
	bundle, err := s.model.Load()
	if err != nil {
		// A corrupt or outdated file counts as not installed, so the user can download again.
		s.log("ENEM model not usable", "error", err)
		return status, nil
	}
	status.Installed = true
	status.Questions = len(bundle.Questions)
	status.Classifier = bundle.Classifier.ID()
	return status, nil
}

// StartModelDownload downloads the published ENEM model and prepares the
// current workspace with its questions, in one background job.
func (s *Service) StartModelDownload() (string, error) {
	if s.jobs == nil {
		return "", ErrNoJobs
	}
	if s.model == nil || !s.release.Available() {
		return "", enemmodel.ErrNotPublished
	}
	return s.jobs.Start("enem", "model", func(ctx context.Context, emit func(int, int, string)) (string, error) {
		emit(0, 3, "downloading the ENEM model")
		if err := s.model.Download(ctx, nil, s.release); err != nil {
			return "", err
		}
		stored, err := s.prepareWorkspace(ctx, emit)
		if err != nil {
			return "", err
		}
		status, err := s.ModelStatus()
		if err != nil {
			return "", err
		}
		s.emitEvent(EventModelInstalled, status)
		return fmt.Sprintf("ENEM model %s, %d questions", status.Classifier, stored), nil
	})
}

// RemoveModel uninstalls the ENEM model; ENEM features disappear with it.
func (s *Service) RemoveModel() error {
	if s.model == nil {
		return nil
	}
	if err := s.model.Remove(); err != nil {
		return err
	}
	s.emitEvent(EventModelInstalled, Status{Published: s.release.Available()})
	return nil
}

// prepareWorkspace stores the model's questions in the current workspace and
// embeds them, once per workspace.
func (s *Service) prepareWorkspace(ctx context.Context, emit func(int, int, string)) (int, error) {
	stored, err := s.storedQuestions()
	if err != nil || stored > 0 {
		return stored, err
	}
	bundle, err := s.model.Load()
	if err != nil {
		return 0, err
	}
	emit(1, 3, "storing ENEM questions")
	stored, err = s.dataset.ImportQuestions(bundle.Questions)
	if err != nil {
		return 0, err
	}
	emit(2, 3, "embedding ENEM questions")
	if _, err := s.dataset.EmbedMissing(ctx); err != nil {
		return 0, err
	}
	return stored, nil
}

func (s *Service) storedQuestions() (int, error) {
	counts, err := s.dataset.Counts()
	if err != nil {
		return 0, err
	}
	total := 0
	for _, c := range counts {
		total += c.Count
	}
	return total, nil
}

// StartGeneration derives questions for noteID with modelID in a background
// job. Results arrive through EventGenerationDone / EventGenerationError.
func (s *Service) StartGeneration(noteID int64, modelID string) (string, error) {
	return s.startNoteJob(noteID, modelID, "derive", func(ctx context.Context, id, judgeModel string, db *sql.DB, note notes.Note, emit func(int, int, string)) (string, error) {
		done, _, err := s.generate(ctx, db, note, modelID, judgeModel, emit)
		if err != nil {
			s.emitEvent(EventGenerationError, GenerationError{JobID: id, NoteID: noteID, Message: publicMessage(err)})
			return "", err
		}
		done.JobID = id
		s.emitEvent(EventGenerationDone, done)
		return fmt.Sprintf("%d questions", done.Stored), nil
	})
}

// startNoteJob checks what every ENEM generation needs (jobs, a valid model
// id, the note, the installed ENEM model and the judge it needs) and runs run
// in a background job with the job id and the workspace captured now.
func (s *Service) startNoteJob(noteID int64, modelID, format string, run func(ctx context.Context, id, judgeModel string, db *sql.DB, note notes.Note, emit func(int, int, string)) (string, error)) (string, error) {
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
	if s.model == nil || !s.model.Installed() {
		return "", ErrNoModel
	}
	judgeModel, err := s.requireJudge(context.Background(), modelID)
	if err != nil {
		return "", err
	}
	db := current.DB()
	idCh := make(chan string, 1)
	jobID, err := s.jobs.Start("enem", format, func(ctx context.Context, emit func(int, int, string)) (string, error) {
		var id string
		select {
		case id = <-idCh:
		case <-ctx.Done():
			return "", ctx.Err()
		}
		return run(ctx, id, judgeModel, db, note, emit)
	})
	if err != nil {
		return "", err
	}
	idCh <- jobID
	return jobID, nil
}

// quizCandidates are the questions a generation served as multiple-choice
// quiz items, and how many of them the quiz checks dropped.
type quizCandidates struct {
	items   []quizzes.ItemInput
	dropped int
}

// generate derives N candidates per base question, has them judged when the
// classifier needs it, and stores for each base question the best candidate or
// the original (Best-of-N). It also returns what it served as multiple-choice
// quiz items.
func (s *Service) generate(ctx context.Context, db *sql.DB, note notes.Note, modelID, judgeModel string, emit func(int, int, string)) (GenerationDone, quizCandidates, error) {
	done := GenerationDone{NoteID: note.ID}
	bases, err := s.derive(ctx, note, modelID, &done, emit)
	if err != nil {
		return done, quizCandidates{}, err
	}
	if judgeModel != "" {
		if err := s.judgeAll(ctx, judgeModel, modelID, bases, emit); err != nil {
			return done, quizCandidates{}, err
		}
	}
	var candidates quizCandidates
	for _, d := range bases {
		if err := s.serve(ctx, db, note.ID, modelID, d, judgeModel != "", &done, &candidates); err != nil {
			return done, quizCandidates{}, err
		}
	}
	if done.Stored == 0 {
		return done, quizCandidates{}, errors.New("the model produced no usable ENEM questions")
	}
	s.log("enem generation finished", "stored", done.Stored, "originals", done.Originals, "rejected", done.Rejected, "failed", done.Failed)
	return done, candidates, nil
}

// derive asks the generator for the candidates of every base question the note
// retrieves. A reply with a bad format counts as failed and yields nothing.
func (s *Service) derive(ctx context.Context, note notes.Note, modelID string, done *GenerationDone, emit func(int, int, string)) ([]derivation, error) {
	// A workspace opened after the download gets the model's questions now.
	if _, err := s.prepareWorkspace(ctx, func(int, int, string) {}); err != nil {
		return nil, err
	}
	hits, err := s.dataset.Retrieve(ctx, truncateRunes(note.BodyMarkdown, queryRunes), baseQuestionsPerNote, enem.Filter{})
	if err != nil {
		return nil, err
	}
	if len(hits) == 0 {
		return nil, ErrNoDataset
	}
	var bases []derivation
	for i, hit := range hits {
		emit(i, len(hits), "deriving ENEM questions")
		generation, err := s.generator.Generate(ctx, hit.Question, "app", modelID)
		if err != nil {
			return nil, err
		}
		if !generation.FormatValid {
			done.Failed++
			continue
		}
		bases = append(bases, derivation{base: hit.Question, pairs: generation.Pairs})
	}
	emit(len(hits), len(hits), "deriving ENEM questions")
	return bases, nil
}

// serve scores the candidates of one base question and stores the rejected
// ones, kept for audit, and the one question the student gets.
func (s *Service) serve(ctx context.Context, db *sql.DB, noteID int64, modelID string, d derivation, judged bool, done *GenerationDone, candidates *quizCandidates) error {
	verdicts, err := s.filter.Check(ctx, d.base, d.pairs, d.judged...)
	if err != nil {
		return err
	}
	if len(verdicts) != len(d.pairs) {
		return fmt.Errorf("filter returned %d verdicts for %d pairs", len(verdicts), len(d.pairs))
	}
	area := string(d.base.Area)
	best := bestCandidate(verdicts, judged)
	var rows []DerivedQuestion
	for i, pair := range d.pairs {
		rejected := verdicts[i].Decision == DecisionRejected
		if rejected {
			done.Rejected++
		}
		if !rejected && i != best {
			continue
		}
		row := DerivedQuestion{Area: area, Model: modelID, Question: pair.Question, Answer: pair.Answer, FilterDecision: verdicts[i].Decision, FilterModel: verdicts[i].Model}
		if verdicts[i].Decision != DecisionUnfiltered {
			p := verdicts[i].PInvalid
			row.PInvalid = &p
		}
		rows = append(rows, row)
	}
	var item quizzes.ItemInput
	var ok bool
	if best >= 0 {
		item, ok = quizItem(d.pairs[best], area)
	} else {
		correct, err := d.base.CorrectAlternative()
		if err != nil {
			return err
		}
		rows = append(rows, DerivedQuestion{Area: area, Model: originalModel, Question: d.base.Stem, Answer: correct, FilterDecision: DecisionUnfiltered})
		item, ok = originalItem(d.base)
		done.Originals++
	}
	done.Stored++
	if ok {
		candidates.items = append(candidates.items, item)
	} else {
		candidates.dropped++
	}
	return storeForBase(db, noteID, d.base.ID, rows)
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
	case errors.Is(err, ErrNoModel):
		return ErrNoModel.Error()
	case errors.Is(err, context.Canceled):
		return "canceled"
	case errors.Is(err, judge.ErrNoAnswer):
		return judgeMessage(err)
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
