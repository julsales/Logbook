package enemstudy

import (
	"errors"
	"testing"

	"logbook/internal/ml/derived"
	"logbook/internal/ml/enemmodel"
	"logbook/internal/quizgen"
	"logbook/internal/quizzes"
)

type payloadHarness struct {
	*harness
	payloads []any
}

func newPayloadHarness(t *testing.T, reply string, filter Filter) *payloadHarness {
	h := &payloadHarness{harness: newHarness(t, reply, filter)}
	h.service.SetEmit(func(event string, payload any) {
		h.events = append(h.events, event)
		h.payloads = append(h.payloads, payload)
	})
	return h
}

func TestENEMQuizDraftIsMultipleChoiceFromTheSiblingGenerator(t *testing.T) {
	h := newPayloadHarness(t, validReply, rejectSecond{})
	if !h.service.QuizAvailable() {
		t.Fatal("QuizAvailable() = false with the ENEM model installed")
	}
	if _, err := h.service.StartQuizGeneration(h.noteID, "qwen3:1.7b"); err != nil {
		t.Fatalf("StartQuizGeneration() error = %v", err)
	}
	if err := h.jobs.wait(t); err != nil {
		t.Fatalf("job error = %v", err)
	}
	if len(h.events) != 1 || h.events[0] != quizgen.EventGenerationDone {
		t.Fatalf("events = %v, want %s", h.events, quizgen.EventGenerationDone)
	}
	done := h.payloads[0].(quizgen.GenerationDone)
	if done.Kind != quizzes.KindENEM || done.JobID != "job-1" || len(done.Draft.Items) != 1 {
		t.Fatalf("done = %+v, want an ENEM draft with the best question", done)
	}
	for _, item := range done.Draft.Items {
		if item.Type != quizzes.ItemMultipleChoice || len(item.Alternatives) != 5 || item.Area != "natureza" || item.Prompt == "Onde ocorre a fotossíntese?" {
			t.Fatalf("draft item = %+v", item)
		}
	}
	quizService := quizzes.NewService(staticWorkspace{h.fixture.Workspace})
	if _, err := quizService.ConfirmDraft(done.Draft.QuizID); err != nil {
		t.Fatal(err)
	}
	quiz, err := quizService.GetQuiz(done.Draft.QuizID)
	if err != nil || quiz.Kind != quizzes.KindENEM {
		t.Fatalf("GetQuiz() = %+v, %v", quiz, err)
	}
	first := quiz.Items[0]
	if first.Answer != "Fotossíntese" || !first.Alternatives[0].Correct {
		t.Fatalf("first item = %+v, want the key A marked correct", first)
	}
	if cards, _ := h.flashcards.ListByNote(h.noteID); len(cards) != 0 {
		t.Fatalf("ENEM quiz created flashcards: %+v", cards)
	}
}

func TestENEMQuizNeedsTheModelAndReportsFailures(t *testing.T) {
	h := newPayloadHarness(t, validReply, nil)
	h.service.generator = derived.Generator{Completer: failingCompleter{}}
	if _, err := h.service.StartQuizGeneration(h.noteID, "qwen3:1.7b"); err != nil {
		t.Fatal(err)
	}
	if err := h.jobs.wait(t); err == nil {
		t.Fatal("job succeeded with a model that did not answer")
	}
	if len(h.events) != 1 || h.events[0] != quizgen.EventGenerationError {
		t.Fatalf("events = %v", h.events)
	}
	if failed := h.payloads[0].(quizgen.GenerationError); failed.Kind != quizzes.KindENEM || failed.Message == "" {
		t.Fatalf("error = %+v", failed)
	}

	h.service.SetModel(&fakeModel{}, enemmodel.Release{})
	if h.service.QuizAvailable() {
		t.Fatal("QuizAvailable() = true without the model")
	}
	if _, err := h.service.StartQuizGeneration(h.noteID, "qwen3:1.7b"); !errors.Is(err, ErrNoModel) {
		t.Fatalf("StartQuizGeneration() error = %v, want ErrNoModel", err)
	}
}

// leakingThirdReply has a third question that the filter ranks first but
// gives its answer away in the prompt, so the quiz checks drop it.
const leakingThirdReply = `[{"pergunta":"Qual processo produz O2 nas plantas?","alternativas":["Fotossíntese", "Respiração", "Fermentação", "Transpiração", "Osmose"],"correta":"A"},{"pergunta":"Onde ocorre a fotossíntese?","alternativas":["Mitocôndria", "Núcleo", "Cloroplasto", "Ribossomo", "Vacúolo"],"correta":"C"},{"pergunta":"A fotossíntese consome dióxido de carbono? Qual gás ela consome?","alternativas":["Oxigênio", "Nitrogênio", "Hidrogênio", "Metano", "Dióxido de carbono"],"correta":"E"}]`

func TestENEMQuizServesTheNextCandidateWhenTheBestFailsTheQuizChecks(t *testing.T) {
	for _, c := range []struct {
		scores   scoredFilter
		prompt   string
		rejected int
	}{
		{scoredFilter{0.3, 0.9, 0.1}, "Qual processo produz O2 nas plantas?", 2},
		// No other candidate passes: the original question.
		{scoredFilter{0.9, 0.9, 0.1}, baseQuestion.Stem, 3},
	} {
		h := newPayloadHarness(t, leakingThirdReply, c.scores)
		if _, err := h.service.StartQuizGeneration(h.noteID, "qwen3:1.7b"); err != nil {
			t.Fatalf("StartQuizGeneration() error = %v", err)
		}
		if err := h.jobs.wait(t); err != nil {
			t.Fatalf("job error = %v", err)
		}
		done := h.payloads[0].(quizgen.GenerationDone)
		if len(done.Draft.Items) != 1 || done.Draft.Items[0].Prompt != c.prompt || done.Rejected != c.rejected {
			t.Fatalf("done = %+v, want %q with %d left out", done, c.prompt, c.rejected)
		}
	}
}
