package enemstudy

import (
	"errors"
	"testing"

	"logbook/internal/ml/derived"
	"logbook/internal/ml/enem"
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

func TestENEMQuizMarksEachQuestionAsGeneratedOrOriginal(t *testing.T) {
	generated := newPayloadHarness(t, validReply, rejectSecond{})
	if _, err := generated.service.StartQuizGeneration(generated.noteID, "qwen3:1.7b"); err != nil {
		t.Fatal(err)
	}
	if err := generated.jobs.wait(t); err != nil {
		t.Fatal(err)
	}
	done := generated.payloads[0].(quizgen.GenerationDone)
	if len(done.Draft.Items) != 1 || done.Draft.Items[0].Origin != quizzes.OriginGenerated {
		t.Fatalf("generated draft = %+v, want origin %q", done.Draft.Items, quizzes.OriginGenerated)
	}

	fallback := newPayloadHarness(t, "not json at all", nil)
	if _, err := fallback.service.StartQuizGeneration(fallback.noteID, "qwen3:1.7b"); err != nil {
		t.Fatal(err)
	}
	if err := fallback.jobs.wait(t); err != nil {
		t.Fatal(err)
	}
	done = fallback.payloads[0].(quizgen.GenerationDone)
	if len(done.Draft.Items) != 1 || done.Draft.Items[0].Origin != quizzes.OriginENEM || done.Draft.Items[0].Prompt != baseQuestion.Stem {
		t.Fatalf("fallback draft = %+v, want original with origin %q", done.Draft.Items, quizzes.OriginENEM)
	}
}

func TestENEMQuizTreatsAWordForWordCopyOfTheBaseAsTheOriginal(t *testing.T) {
	// Candidate 0 repeats baseQuestion.Stem ("Qual processo libera O2?") word for
	// word with different case and punctuation.
	copyFirstReply := `[{"pergunta":"  qual processo libera o2  ","alternativas":["Fotossíntese", "Respiração", "Fermentação", "Digestão", "Osmose"],"correta":"A"},{"pergunta":"Onde ocorre a fotossíntese?","alternativas":["Mitocôndria", "Núcleo", "Cloroplasto", "Ribossomo", "Vacúolo"],"correta":"C"},{"pergunta":"Qual gás a fotossíntese consome?","alternativas":["O2", "N2", "H2", "CH4", "CO2"],"correta":"E"}]`

	t.Run("prefers a genuine new candidate over a word-for-word copy", func(t *testing.T) {
		h := newPayloadHarness(t, copyFirstReply, scoredFilter{0.05, 0.2, 0.9})
		if _, err := h.service.StartQuizGeneration(h.noteID, "qwen3:1.7b"); err != nil {
			t.Fatal(err)
		}
		if err := h.jobs.wait(t); err != nil {
			t.Fatal(err)
		}
		done := h.payloads[0].(quizgen.GenerationDone)
		if len(done.Draft.Items) != 1 || done.Draft.Items[0].Prompt != "Onde ocorre a fotossíntese?" || done.Draft.Items[0].Origin != quizzes.OriginGenerated {
			t.Fatalf("draft = %+v, want the new question as generated", done.Draft.Items)
		}
	})

	t.Run("serves the original ENEM question when no genuine candidate passes", func(t *testing.T) {
		h := newPayloadHarness(t, copyFirstReply, scoredFilter{0.05, 0.9, 0.9})
		if _, err := h.service.StartQuizGeneration(h.noteID, "qwen3:1.7b"); err != nil {
			t.Fatal(err)
		}
		if err := h.jobs.wait(t); err != nil {
			t.Fatal(err)
		}
		done := h.payloads[0].(quizgen.GenerationDone)
		if len(done.Draft.Items) != 1 || done.Draft.Items[0].Prompt != baseQuestion.Stem || done.Draft.Items[0].Origin != quizzes.OriginENEM {
			t.Fatalf("draft = %+v, want the original with origin %q", done.Draft.Items, quizzes.OriginENEM)
		}
		usable, err := h.service.ListUsable(h.noteID)
		if err != nil || len(usable) != 1 || usable[0].Model != originalModel {
			t.Fatalf("usable = %+v, %v, want model %q", usable, err, originalModel)
		}
	})
}

func TestENEMQuizDropsRepeatedQuestionsAcrossBaseQuestions(t *testing.T) {
	h := newPayloadHarness(t, validReply, nil)
	secondBase := enem.Question{
		ID:           "2023-101",
		Year:         2023,
		Number:       101,
		Area:         enem.AreaNatureza,
		Stem:         "Qual organela realiza a respiração celular?",
		Alternatives: []string{"Mitocôndria", "Cloroplasto", "Núcleo", "Ribossomo", "Vacúolo"},
		AnswerKey:    "A",
	}
	if _, err := h.fixture.DB().Exec(`INSERT INTO enem_questions (id, year, number, area, stem, alternatives_json, answer_key) VALUES (?, ?, ?, ?, ?, '[]', ?)`,
		secondBase.ID, secondBase.Year, secondBase.Number, secondBase.Area, secondBase.Stem, secondBase.AnswerKey); err != nil {
		t.Fatalf("insert second base question: %v", err)
	}
	h.service.dataset = fakeDataset{hits: []enem.Hit{{Question: baseQuestion, Score: 0.9}, {Question: secondBase, Score: 0.8}}}
	if _, err := h.service.StartQuizGeneration(h.noteID, "qwen3:1.7b"); err != nil {
		t.Fatal(err)
	}
	if err := h.jobs.wait(t); err != nil {
		t.Fatal(err)
	}
	done := h.payloads[0].(quizgen.GenerationDone)
	if len(done.Draft.Items) != 1 {
		t.Fatalf("draft items = %+v, want repeated question kept once", done.Draft.Items)
	}
}

func TestENEMQuizPreservesBaseTextAboveGeneratedCommand(t *testing.T) {
	baseText := "Três décadas — de 1884 a 1914 — separam a corrida imperialista na África da Primeira Guerra Mundial. ARENDT, H. As origens do totalitarismo, 2012."
	origCommand := "O processo histórico citado contribuiu para a eclosão da guerra na medida em que"
	enemBase := enem.Question{
		ID:           "2014-23",
		Year:         2014,
		Number:       23,
		Area:         enem.AreaHumanas,
		Stem:         baseText + "\n" + origCommand,
		Alternatives: []string{"acirrou disputas territoriais", "extinguiu alianças", "reduziu exércitos", "unificou moedas", "impediu o comércio"},
		AnswerKey:    "A",
	}
	reply := `[{"pergunta":"` + origCommand + `","alternativas":["A","B","C","D","E"],"correta":"A"},{"pergunta":"Considerando o fragmento, qual característica marcou a transição entre os séculos XIX e XX?","alternativas":["A corrida imperialista sobre a África e a Ásia","A dissolução imediata das potências europeias","O fim definitivo das disputas coloniais","A criação de um governo único mundial","A ausência de movimentos nacionalistas"],"correta":"A"},{"pergunta":"De acordo com o texto, qual evento encerra o período de 1884 a 1914?","alternativas":["A Revolução Industrial","A Primeira Guerra Mundial","A Guerra Fria","A Independência do Brasil","A Queda do Muro de Berlim"],"correta":"B"}]`

	h := newPayloadHarness(t, reply, scoredFilter{0.05, 0.2, 0.8})
	if _, err := h.fixture.DB().Exec(`INSERT INTO enem_questions (id, year, number, area, stem, alternatives_json, answer_key) VALUES (?, ?, ?, ?, ?, '[]', ?)`,
		enemBase.ID, enemBase.Year, enemBase.Number, enemBase.Area, enemBase.Stem, enemBase.AnswerKey); err != nil {
		t.Fatalf("insert enem base: %v", err)
	}
	h.service.dataset = fakeDataset{hits: []enem.Hit{{Question: enemBase, Score: 0.9}}}

	if _, err := h.service.StartQuizGeneration(h.noteID, "gemma3:4b"); err != nil {
		t.Fatalf("StartQuizGeneration() error = %v", err)
	}
	if err := h.jobs.wait(t); err != nil {
		t.Fatalf("job error = %v", err)
	}
	done := h.payloads[0].(quizgen.GenerationDone)
	if len(done.Draft.Items) != 1 {
		t.Fatalf("draft items = %+v, want 1 item", done.Draft.Items)
	}
	item := done.Draft.Items[0]
	wantPrompt := baseText + "\n\nConsiderando o fragmento, qual característica marcou a transição entre os séculos XIX e XX?"
	if item.Prompt != wantPrompt {
		t.Fatalf("prompt = %q, want %q", item.Prompt, wantPrompt)
	}
	if item.Origin != quizzes.OriginGenerated {
		t.Fatalf("origin = %q, want %q", item.Origin, quizzes.OriginGenerated)
	}
}
