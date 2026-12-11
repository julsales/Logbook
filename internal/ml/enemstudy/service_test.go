package enemstudy

import (
	"context"
	"errors"
	"testing"
	"time"

	"logbook/internal/flashcards"
	"logbook/internal/ml/derived"
	"logbook/internal/ml/enem"
	"logbook/internal/ml/enemmodel"
	"logbook/internal/ml/validity"
	"logbook/internal/notes"
	"logbook/internal/quizzes"
	"logbook/internal/review"
	"logbook/internal/testing/dbtest"
	"logbook/internal/workspace"
)

type staticWorkspace struct{ ws *workspace.Workspace }

func (p staticWorkspace) Current() (*workspace.Workspace, error) { return p.ws, nil }

// fakeJobs runs the job in the background like app.Operations and lets the
// test wait for it, since the service hands the job id over only after Start returns.
type fakeJobs struct{ done chan error }

func (j *fakeJobs) Start(_, _ string, run func(context.Context, func(int, int, string)) (string, error)) (string, error) {
	j.done = make(chan error, 1)
	go func() {
		_, err := run(context.Background(), func(int, int, string) {})
		j.done <- err
	}()
	return "job-1", nil
}

func (j *fakeJobs) wait(t *testing.T) error {
	t.Helper()
	select {
	case err := <-j.done:
		return err
	case <-time.After(10 * time.Second):
		t.Fatal("generation job did not finish")
		return nil
	}
}

var baseQuestion = enem.Question{ID: "2023-100", Year: 2023, Number: 100, Area: enem.AreaNatureza, Stem: "Qual processo libera O2?", Alternatives: []string{"Fotossíntese", "Respiração", "Fermentação", "Digestão", "Osmose"}, AnswerKey: "A"}

type fakeDataset struct{ hits []enem.Hit }

func (f fakeDataset) Retrieve(context.Context, string, int, enem.Filter) ([]enem.Hit, error) {
	return f.hits, nil
}
func (fakeDataset) ImportQuestions(q []enem.Question) (int, error) { return len(q), nil }
func (fakeDataset) EmbedMissing(context.Context) (int, error)      { return 0, nil }
func (f fakeDataset) Counts() ([]enem.AreaCount, error) {
	return []enem.AreaCount{{Year: 2023, Area: enem.AreaNatureza, Count: len(f.hits)}}, nil
}

type fakeCompleter struct{ reply string }

func (f fakeCompleter) Complete(context.Context, string, string, string) (string, error) {
	return f.reply, nil
}

const validReply = `[{"pergunta":"Qual processo produz O2 nas plantas?","alternativas":["Fotossíntese", "Respiração", "Fermentação", "Transpiração", "Osmose"],"correta":"A"},{"pergunta":"Onde ocorre a fotossíntese?","alternativas":["Mitocôndria", "Núcleo", "Cloroplasto", "Ribossomo", "Vacúolo"],"correta":"C"},{"pergunta":"Qual gás a fotossíntese consome?","alternativas":["O2", "N2", "H2", "CH4", "CO2"],"correta":"E"}]`

// rejectSecond mimics the RF06 classifier: the second pair is rejected.
type rejectSecond struct{}

func (rejectSecond) Judges() []validity.ForJudge { return nil }

func (rejectSecond) Check(_ context.Context, _ enem.Question, pairs []derived.Pair, _ ...map[string]float64) ([]Verdict, error) {
	verdicts := make([]Verdict, len(pairs))
	for i := range pairs {
		verdicts[i] = Verdict{Decision: DecisionApproved, PInvalid: 0.1, Model: "logreg"}
	}
	verdicts[1] = Verdict{Decision: DecisionRejected, PInvalid: 0.9, Model: "logreg"}
	return verdicts, nil
}

type harness struct {
	fixture    *dbtest.WorkspaceFixture
	service    *Service
	jobs       *fakeJobs
	review     *review.Service
	flashcards *flashcards.Service
	noteID     int64
	events     []string
	payloads   []any
}

// done is the payload of the last finished generation.
func (h *harness) done(t *testing.T) GenerationDone {
	t.Helper()
	for i := len(h.payloads) - 1; i >= 0; i-- {
		if done, ok := h.payloads[i].(GenerationDone); ok {
			return done
		}
	}
	t.Fatalf("no generation finished: %v", h.events)
	return GenerationDone{}
}

func newHarness(t *testing.T, reply string, filter Filter) *harness {
	t.Helper()
	fixture := dbtest.NewWorkspace(t)
	provider := staticWorkspace{fixture.Workspace}
	noteService := notes.NewService(provider)
	reviewService := review.NewService(provider)
	cards := flashcards.NewService(provider, reviewService)
	quizService := quizzes.NewService(provider)
	note, err := noteService.Create("Fotossíntese", "As plantas liberam oxigênio pela fotossíntese.")
	if err != nil {
		t.Fatalf("Create() note error = %v", err)
	}
	if _, err := fixture.DB().Exec(`INSERT INTO enem_questions (id, year, number, area, stem, alternatives_json, answer_key) VALUES (?, ?, ?, ?, ?, '[]', ?)`,
		baseQuestion.ID, baseQuestion.Year, baseQuestion.Number, baseQuestion.Area, baseQuestion.Stem, baseQuestion.AnswerKey); err != nil {
		t.Fatalf("insert base question: %v", err)
	}
	jobs := &fakeJobs{}
	dataset := fakeDataset{hits: []enem.Hit{{Question: baseQuestion, Score: 0.9}}}
	service := NewService(provider, noteService, dataset, derived.Generator{Completer: fakeCompleter{reply}}, filter, cards, quizService, nil)
	service.SetJobStarter(jobs)
	service.SetModel(&fakeModel{installed: true, bundle: modelBundle(nil)}, enemmodel.Release{})
	h := &harness{fixture: fixture, service: service, jobs: jobs, review: reviewService, flashcards: cards, noteID: note.ID}
	service.SetEmit(func(event string, payload any) {
		h.events = append(h.events, event)
		h.payloads = append(h.payloads, payload)
	})
	return h
}

func (h *harness) generate(t *testing.T) {
	t.Helper()
	if _, err := h.service.StartGeneration(h.noteID, "qwen3:1.7b"); err != nil {
		t.Fatalf("StartGeneration() error = %v", err)
	}
	if err := h.jobs.wait(t); err != nil {
		t.Fatalf("generation job error = %v", err)
	}
}

func TestQuizServesOnlyUnrejectedENEMQuestionsWithoutFlashcards(t *testing.T) {
	h := newHarness(t, validReply, rejectSecond{})
	h.generate(t)
	if len(h.events) != 1 || h.events[0] != EventGenerationDone {
		t.Fatalf("events = %v, want done", h.events)
	}

	usable, err := h.service.ListUsable(h.noteID)
	if err != nil {
		t.Fatalf("ListUsable() error = %v", err)
	}
	if len(usable) != 1 {
		t.Fatalf("usable = %+v, want the best of the approved pairs", usable)
	}
	for _, q := range usable {
		if q.FilterDecision != DecisionApproved || q.Area != "natureza" || !q.Synthetic || q.PInvalid == nil || q.Question == "Onde ocorre a fotossíntese?" {
			t.Fatalf("unexpected usable question %+v", q)
		}
	}

	started, err := h.service.StartQuiz(h.noteID)
	if err != nil {
		t.Fatalf("StartQuiz() error = %v", err)
	}
	if len(started.Questions) != 1 {
		t.Fatalf("quiz questions = %+v", started.Questions)
	}
	for _, q := range started.Questions {
		if q.Area != "natureza" || q.Prompt == "Onde ocorre a fotossíntese?" {
			t.Fatalf("quiz served a rejected or untagged question %+v", q)
		}
	}
	cards, err := h.flashcards.ListByNote(h.noteID)
	if err != nil {
		t.Fatalf("ListByNote() error = %v", err)
	}
	if len(cards) != 0 {
		t.Fatalf("quiz created flashcards: %+v", cards)
	}

	// Regenerating replaces the pending rows instead of piling them up.
	h.generate(t)
	usable, _ = h.service.ListUsable(h.noteID)
	if len(usable) != 1 {
		t.Fatalf("after regeneration usable = %d, want 1", len(usable))
	}
}

func TestFlashcardsOnlyAfterConfirmationAndHistoryKeepsArea(t *testing.T) {
	h := newHarness(t, validReply, nil)
	h.generate(t)
	usable, err := h.service.ListUsable(h.noteID)
	if err != nil || len(usable) != 1 {
		t.Fatalf("ListUsable() = %+v, %v; want one unfiltered pair", usable, err)
	}
	if usable[0].FilterDecision != DecisionUnfiltered || usable[0].PInvalid != nil {
		t.Fatalf("unfiltered verdict stored as %+v", usable[0])
	}
	if cards, _ := h.flashcards.ListByNote(h.noteID); len(cards) != 0 {
		t.Fatalf("flashcards created before confirmation: %+v", cards)
	}

	created, err := h.service.ConfirmFlashcards(h.noteID, []int64{usable[0].ID, 9999})
	if err != nil {
		t.Fatalf("ConfirmFlashcards() error = %v", err)
	}
	if len(created) != 1 {
		t.Fatalf("created = %+v, want 1 card", created)
	}
	for _, card := range created {
		if card.ENEMArea != "natureza" || card.ENEMBaseQuestionID != baseQuestion.ID || card.ReviewItemID == 0 {
			t.Fatalf("card missing ENEM origin or FSRS item: %+v", card)
		}
	}

	again, err := h.service.ConfirmFlashcards(h.noteID, []int64{usable[0].ID})
	if err != nil || len(again) != 0 {
		t.Fatalf("second confirmation = %+v, %v; want no duplicates", again, err)
	}
	if cards, _ := h.flashcards.ListByNote(h.noteID); len(cards) != 1 {
		t.Fatalf("flashcards after double confirm = %d, want 1", len(cards))
	}

	if _, err := h.review.Rate(created[0].ReviewItemID, "good"); err != nil {
		t.Fatalf("Rate() error = %v", err)
	}
	history, err := h.review.ListHistory(h.noteID)
	if err != nil || len(history) != 1 || history[0].Area != "natureza" {
		t.Fatalf("ListHistory() = %+v, %v; want one entry tagged natureza", history, err)
	}
}

// failingCompleter is a model that does not answer.
type failingCompleter struct{}

func (failingCompleter) Complete(context.Context, string, string, string) (string, error) {
	return "", errors.New("connection refused")
}

func TestGenerationFailureEmitsErrorAndStartQuizNeedsQuestions(t *testing.T) {
	h := newHarness(t, validReply, nil)
	h.service.generator = derived.Generator{Completer: failingCompleter{}}
	if _, err := h.service.StartGeneration(h.noteID, "qwen3:1.7b"); err != nil {
		t.Fatalf("StartGeneration() error = %v", err)
	}
	if err := h.jobs.wait(t); err == nil {
		t.Fatal("job succeeded with a model that did not answer")
	}
	if len(h.events) != 1 || h.events[0] != EventGenerationError {
		t.Fatalf("events = %v, want error", h.events)
	}
	if _, err := h.service.StartQuiz(h.noteID); !errors.Is(err, ErrNoQuestions) {
		t.Fatalf("StartQuiz() error = %v, want ErrNoQuestions", err)
	}
	if _, err := h.service.StartGeneration(h.noteID, "bad model id!"); err == nil {
		t.Fatal("StartGeneration() accepted an invalid model id")
	}
}
