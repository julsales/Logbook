package enemstudy

import (
	"context"
	"encoding/json"
	"errors"
	"slices"
	"strings"
	"sync"
	"testing"
	"time"

	"logbook/internal/ai"
	"logbook/internal/ml/derived"
	"logbook/internal/ml/enem"
	"logbook/internal/ml/judge"
	"logbook/internal/ml/validity"
	"logbook/internal/notes"
	"logbook/internal/quizgen"
	"logbook/internal/quizzes"
)

// scoredFilter gives the three candidates of each base question these
// P(invalid) values, with a threshold of 0.5.
type scoredFilter [3]float64

func (scoredFilter) Judges() []validity.ForJudge { return nil }

func (f scoredFilter) Check(_ context.Context, _ enem.Question, pairs []derived.Pair, _ ...map[string]float64) ([]Verdict, error) {
	verdicts := make([]Verdict, len(pairs))
	for i := range pairs {
		verdicts[i] = Verdict{Decision: DecisionApproved, PInvalid: f[i], Model: "logreg"}
		if f[i] >= 0.5 {
			verdicts[i].Decision = DecisionRejected
		}
	}
	return verdicts, nil
}

func usableQuestions(t *testing.T, h *harness) []DerivedQuestion {
	t.Helper()
	usable, err := h.service.ListUsable(h.noteID)
	if err != nil {
		t.Fatalf("ListUsable() error = %v", err)
	}
	return usable
}

func TestServesOnlyTheBestCandidateOfEachBaseQuestion(t *testing.T) {
	h := newHarness(t, validReply, scoredFilter{0.3, 0.1, 0.9})
	h.generate(t)
	usable := usableQuestions(t, h)
	if len(usable) != 1 || usable[0].Question != "Onde ocorre a fotossíntese?" || !usable[0].Synthetic || *usable[0].PInvalid != 0.1 {
		t.Fatalf("usable = %+v, want only the candidate with the lowest P(invalid)", usable)
	}
	done := h.done(t)
	if done.Stored != 1 || done.Rejected != 1 || done.Originals != 0 {
		t.Fatalf("done = %+v", done)
	}
}

func TestFallsBackToTheOriginalQuestionWhenNoCandidatePasses(t *testing.T) {
	h := newHarness(t, validReply, scoredFilter{0.8, 0.7, 0.9})
	h.generate(t)
	usable := usableQuestions(t, h)
	if len(usable) != 1 {
		t.Fatalf("usable = %+v, want the original question", usable)
	}
	got := usable[0]
	if got.Question != baseQuestion.Stem || got.Answer != "Fotossíntese" || got.Synthetic || got.PInvalid != nil || got.Area != "natureza" {
		t.Fatalf("original served as %+v", got)
	}
	if done := h.done(t); done.Stored != 1 || done.Rejected != 3 || done.Originals != 1 {
		t.Fatalf("done = %+v", done)
	}

	// An original already turned into a card is not offered a second time.
	if cards, err := h.service.ConfirmFlashcards(h.noteID, []int64{got.ID}); err != nil || len(cards) != 1 {
		t.Fatalf("ConfirmFlashcards() = %+v, %v", cards, err)
	}
	h.generate(t)
	if usable := usableQuestions(t, h); len(usable) != 1 || usable[0].FlashcardID == 0 {
		t.Fatalf("after regeneration usable = %+v, want only the confirmed original", usable)
	}
}

func TestENEMQuizServesTheOriginalAsMultipleChoice(t *testing.T) {
	h := newHarness(t, validReply, scoredFilter{0.8, 0.7, 0.9})
	var preview quizzes.DraftPreview
	h.service.SetEmit(func(event string, payload any) {
		if done, ok := payload.(quizgen.GenerationDone); ok {
			preview = done.Draft
		}
	})
	if _, err := h.service.StartQuizGeneration(h.noteID, "qwen3:1.7b"); err != nil {
		t.Fatalf("StartQuizGeneration() error = %v", err)
	}
	if err := h.jobs.wait(t); err != nil {
		t.Fatalf("quiz job error = %v", err)
	}
	if len(preview.Items) != 1 || preview.Items[0].Prompt != baseQuestion.Stem || preview.Items[0].Type != quizzes.ItemMultipleChoice {
		t.Fatalf("preview = %+v, want the original question as multiple choice", preview)
	}
}

// judgeClient answers as Ollama would: a candidate whose command is in good
// passes, every other one fails.
type judgeClient struct {
	think     []bool
	good      string
	broken    bool
	calls     []string
	sequence  []string // what was loaded and freed, in order
	onJudge   func()
	unloadErr error
	mu        sync.Mutex
}

func (c *judgeClient) note(event string) {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.sequence = append(c.sequence, event)
}

func (c *judgeClient) count(prefix string) int {
	c.mu.Lock()
	defer c.mu.Unlock()
	n := 0
	for _, event := range c.sequence {
		if strings.HasPrefix(event, prefix) {
			n++
		}
	}
	return n
}

func (c *judgeClient) CompleteJudge(_ context.Context, model, _, user string, _ json.RawMessage, think bool) (string, error) {
	c.calls = append(c.calls, model)
	c.think = append(c.think, think)
	c.note("judge " + model)
	if c.onJudge != nil {
		c.onJudge()
	}
	if c.broken {
		return "no idea", nil
	}
	key := user[strings.LastIndex(user, "Gabarito marcado pelo modelo: ")+len("Gabarito marcado pelo modelo: "):][:1]
	ok := "false"
	if strings.Contains(user, "Comando: "+c.good+"\n") {
		ok = "true"
	}
	var judgements []string
	for _, letter := range enem.AlternativeLetters {
		correct := "false"
		if letter == key {
			correct = "true"
		}
		judgements = append(judgements, `{"letra":"`+letter+`","correta":`+correct+`,"motivo":"m"}`)
	}
	return `{"julgamentos":[` + strings.Join(judgements, ",") + `],"consistente_gabarito":` + ok + `,"mesmo_conteudo":true,"independente":true,"concorda_com_comando":true,"mantem_a_area":true,"qualidade":3,"motivo":"m"}`, nil
}

func (c *judgeClient) UnloadModel(_ context.Context, model string) error {
	c.note("unload " + model)
	return c.unloadErr
}

// recordingCompleter notes when the generator is asked.
type recordingCompleter struct{ client *judgeClient }

func (r recordingCompleter) Complete(_ context.Context, model, _, _ string) (string, error) {
	r.client.note("generate " + model)
	return validReply, nil
}

// judgedHarness wires a classifier trained with llama3.1:8b that rejects a
// question the judge did not find consistent, the real runner and a fake Ollama.
func judgedHarness(t *testing.T, client *judgeClient, installed ...string) *harness {
	t.Helper()
	classifier := &validity.Classifier{
		Family: "decision_tree", Params: "judge", Threshold: 0.5, FeatureNames: []string{"juiz_consistente_gabarito"},
		Judge: &validity.JudgeSpec{Name: "llama-3.1-8b", Ollama: "llama3.1:8b", Prompt: judge.PromptVersion()},
		Tree:  &validity.Tree{Root: &validity.TreeNode{Feature: 0, Threshold: 0.5, Left: &validity.TreeNode{Proba: 0.9}, Right: &validity.TreeNode{Proba: 0.1}}},
	}
	h := newHarness(t, validReply, validity.NewFilter(classifier, answerEmbedder{}))
	h.service.generator = derived.Generator{Completer: recordingCompleter{client}}
	h.service.SetJudging(Judging{
		Runner:    &judge.Runner{Client: client},
		Installed: func(context.Context) ([]string, error) { return installed, nil },
		Hardware:  func() ai.Hardware { return ai.Hardware{VRAMGB: 16, RAMGB: 31} },
	})
	return h
}

func TestPairedJudgeChoosesWhichCandidateIsServed(t *testing.T) {
	client := &judgeClient{good: "Qual gás a fotossíntese consome?"}
	h := judgedHarness(t, client, "llama3.1:8b")
	h.generate(t)
	usable := usableQuestions(t, h)
	if len(usable) != 1 || usable[0].Question != client.good || usable[0].FilterDecision != DecisionApproved {
		t.Fatalf("usable = %+v, want the candidate the judge passed", usable)
	}
	if want := []string{"llama3.1:8b", "llama3.1:8b", "llama3.1:8b"}; !slices.Equal(client.calls, want) {
		t.Fatalf("judge calls = %v, want one per candidate by the judge paired with qwen", client.calls)
	}
}

func TestGeneratorAndJudgeTakeTurnsAndNeitherStaysLoaded(t *testing.T) {
	client := &judgeClient{}
	h := judgedHarness(t, client, "llama3.1:8b")
	h.generate(t)
	want := []string{
		"unload llama3.1:8b",
		"generate qwen3:1.7b",
		"unload qwen3:1.7b",
		"judge llama3.1:8b", "judge llama3.1:8b", "judge llama3.1:8b",
		"unload llama3.1:8b",
		"unload qwen3:1.7b", "unload llama3.1:8b", "unload nomic-embed-text",
	}
	if !slices.Equal(client.sequence, want) {
		t.Fatalf("sequence = %v\nwant %v", client.sequence, want)
	}
}

func TestAJudgeThatDoesNotFitServesTheOriginalsAndSaysWhy(t *testing.T) {
	client := &judgeClient{}
	h := judgedHarness(t, client)
	h.service.judging.Hardware = func() ai.Hardware { return ai.Hardware{VRAMGB: 4, RAMGB: 7.6} }
	status, err := h.service.JudgeStatus(context.Background(), "qwen3:1.7b")
	if err != nil || !status.Unchecked || status.Required || !status.BelowMinimum || status.TooLarge != "" || status.MemoryGB != 0 {
		t.Fatalf("JudgeStatus() = %+v, %v", status, err)
	}
	h.generate(t)
	usable := usableQuestions(t, h)
	if len(usable) != 1 || usable[0].Synthetic {
		t.Fatalf("usable = %+v, want the original question", usable)
	}
	if len(client.sequence) != 0 {
		t.Fatalf("models were used for questions nothing can check: %v", client.sequence)
	}
}

func TestAJudgesClassifierNeverScoresAnotherJudge(t *testing.T) {
	h := judgedHarness(t, &judgeClient{}, "llama3.1:8b")
	// The only classifier was fitted on a llama judge, so a llama generator
	// cannot be checked, whatever other judge is installed.
	status, err := h.service.JudgeStatus(context.Background(), "llama3.2:3b")
	if err != nil || !status.Unchecked || status.Model != "" || status.TooLarge != "" || status.BelowMinimum {
		t.Fatalf("JudgeStatus() = %+v, %v", status, err)
	}
}

// parallelJobs starts every job at once.
type parallelJobs struct{ done chan error }

func (p parallelJobs) Start(_, _ string, run func(context.Context, func(int, int, string)) (string, error)) (string, error) {
	go func() {
		_, err := run(context.Background(), func(int, int, string) {})
		p.done <- err
	}()
	return "job", nil
}

func TestASecondJobDoesNotGenerateWhileTheFirstIsJudging(t *testing.T) {
	judging, resume := make(chan struct{}), make(chan struct{})
	client := &judgeClient{}
	var once sync.Once
	client.onJudge = func() {
		once.Do(func() { close(judging); <-resume })
	}
	h := judgedHarness(t, client, "llama3.1:8b")
	jobs := parallelJobs{done: make(chan error, 2)}
	h.service.SetJobStarter(jobs)
	h.service.SetEmit(func(string, any) {})
	// Two notes: a second start for the same note joins the first job.
	start := func(noteID int64) {
		if _, err := h.service.StartGeneration(noteID, "qwen3:1.7b"); err != nil {
			t.Fatalf("StartGeneration() error = %v", err)
		}
	}
	start(h.noteID)
	<-judging
	start(otherNote(t, h))
	time.Sleep(200 * time.Millisecond)
	if got := client.count("generate"); got != 1 {
		t.Fatalf("generations while the first job judges = %d, want 1", got)
	}
	close(resume)
	for range 2 {
		select {
		case err := <-jobs.done:
			if err != nil {
				t.Fatalf("job error = %v", err)
			}
		case <-time.After(10 * time.Second):
			t.Fatal("job did not finish")
		}
	}
	if got := client.count("generate"); got != 2 {
		t.Fatalf("generations = %d, want 2", got)
	}
}

func TestAnUnreadableJudgeReplyIsScoredAsNoVerdict(t *testing.T) {
	h := judgedHarness(t, &judgeClient{broken: true}, "llama3.1:8b")
	h.generate(t)
	usable := usableQuestions(t, h)
	if len(usable) != 1 || usable[0].Synthetic {
		t.Fatalf("usable = %+v, want the original when the classifier rejects every unjudged candidate", usable)
	}
}

func TestMissingJudgeStopsGenerationAndIsReported(t *testing.T) {
	h := judgedHarness(t, &judgeClient{}, "qwen3:1.7b")
	status, err := h.service.JudgeStatus(context.Background(), "qwen3:1.7b")
	if err != nil {
		t.Fatalf("JudgeStatus() error = %v", err)
	}
	if !status.Required || status.Installed || status.Model != "llama3.1:8b" || status.SizeGB <= 0 {
		t.Fatalf("status = %+v", status)
	}
	if _, err := h.service.StartGeneration(h.noteID, "qwen3:1.7b"); !errors.Is(err, ErrJudgeMissing) {
		t.Fatalf("StartGeneration() error = %v, want ErrJudgeMissing", err)
	}
	if _, err := h.service.StartQuizGeneration(h.noteID, "qwen3:1.7b"); !errors.Is(err, ErrJudgeMissing) {
		t.Fatalf("StartQuizGeneration() error = %v, want ErrJudgeMissing", err)
	}
}

func TestNoJudgeIsAskedForAClassifierThatDoesNotReadOne(t *testing.T) {
	h := newHarness(t, validReply, nil)
	status, err := h.service.JudgeStatus(context.Background(), "qwen3:1.7b")
	if err != nil || status.Required {
		t.Fatalf("JudgeStatus() = %+v, %v", status, err)
	}
}

// cancelableJobs starts every job at once and hands out their cancels.
type cancelableJobs struct {
	done    chan error
	cancels chan context.CancelFunc
}

func (c cancelableJobs) Start(_, _ string, run func(context.Context, func(int, int, string)) (string, error)) (string, error) {
	ctx, cancel := context.WithCancel(context.Background())
	c.cancels <- cancel
	go func() {
		_, err := run(ctx, func(int, int, string) {})
		c.done <- err
	}()
	return "job", nil
}

func TestAJobWaitingForItsTurnCanBeCanceled(t *testing.T) {
	judging, resume := make(chan struct{}), make(chan struct{})
	client := &judgeClient{}
	var once sync.Once
	client.onJudge = func() {
		once.Do(func() { close(judging); <-resume })
	}
	h := judgedHarness(t, client, "llama3.1:8b")
	jobs := cancelableJobs{done: make(chan error, 2), cancels: make(chan context.CancelFunc, 2)}
	h.service.SetJobStarter(jobs)
	h.service.SetEmit(func(string, any) {})
	// Two notes: a second start for the same note joins the first job.
	for _, noteID := range []int64{h.noteID, otherNote(t, h)} {
		if _, err := h.service.StartGeneration(noteID, "qwen3:1.7b"); err != nil {
			t.Fatal(err)
		}
		if len(jobs.cancels) == 1 {
			<-judging
		}
	}
	<-jobs.cancels
	cancelSecond := <-jobs.cancels
	cancelSecond()
	select {
	case err := <-jobs.done:
		if !errors.Is(err, context.Canceled) {
			t.Fatalf("waiting job ended with %v", err)
		}
	case <-time.After(5 * time.Second):
		t.Fatal("the canceled job is still waiting for the first one")
	}
	close(resume)
	if err := <-jobs.done; err != nil {
		t.Fatalf("first job = %v", err)
	}
}

func TestOllamaNotAnsweringIsNotReportedAsAFullMemory(t *testing.T) {
	client := &judgeClient{unloadErr: errors.New("connection refused")}
	h := judgedHarness(t, client, "llama3.1:8b")
	_, _, err := h.service.generate(context.Background(), h.fixture.DB(), mustNote(t, h), "qwen3:1.7b", mustPlan(t, h), func(int, int, string) {})
	if err == nil || errors.Is(err, judge.ErrNotFreed) {
		t.Fatalf("generate() error = %v, want the underlying failure", err)
	}
	// It went on to the generator, and stopped at the swap it could not confirm.
	if client.count("generate") != 1 || client.count("judge") != 0 {
		t.Fatalf("sequence = %v", client.sequence)
	}
}

func mustNote(t *testing.T, h *harness) notes.Note {
	t.Helper()
	note, err := h.service.notes.Get(h.noteID)
	if err != nil {
		t.Fatal(err)
	}
	return note
}

func mustPlan(t *testing.T, h *harness) plan {
	t.Helper()
	planned, err := h.service.requireJudge(context.Background(), "qwen3:1.7b")
	if err != nil {
		t.Fatal(err)
	}
	return planned
}

func TestAQwenGeneratorWithAQwenOnlyClassifierGetsTheOriginals(t *testing.T) {
	client := &judgeClient{}
	h := judgedHarness(t, client, "qwen3:14b")
	h.service.filter = validity.NewFilter(&validity.Classifier{
		Family: "decision_tree", Params: "judge", Threshold: 0.5, FeatureNames: []string{"juiz_consistente_gabarito"},
		Judge: &validity.JudgeSpec{Name: "qwen3-14b", Ollama: "qwen3:14b", Prompt: judge.PromptVersion()},
		Tree:  &validity.Tree{Root: &validity.TreeNode{Proba: 0.1}},
	}, answerEmbedder{})
	status, err := h.service.JudgeStatus(context.Background(), "qwen3:1.7b")
	if err != nil || !status.Unchecked || status.BelowMinimum || status.TooLarge != "" {
		t.Fatalf("JudgeStatus() = %+v, %v", status, err)
	}
	h.generate(t)
	usable := usableQuestions(t, h)
	if len(usable) != 1 || usable[0].Synthetic || len(client.sequence) != 0 {
		t.Fatalf("usable = %+v, models used = %v; want the original and no model", usable, client.sequence)
	}
}

func TestTheModelSaysWhetherItsJudgeReasons(t *testing.T) {
	yes := true
	client := &judgeClient{}
	h := judgedHarness(t, client, "qwen3:14b")
	h.service.filter = validity.NewFilter(&validity.Classifier{
		Family: "decision_tree", Params: "judge", Threshold: 0.5, FeatureNames: []string{"juiz_consistente_gabarito"},
		Judge: &validity.JudgeSpec{Name: "qwen3-14b", Ollama: "qwen3:14b", Prompt: judge.PromptVersion(), Reasoning: &yes},
		Tree:  &validity.Tree{Root: &validity.TreeNode{Proba: 0.1}},
	}, answerEmbedder{})
	if _, err := h.service.StartGeneration(h.noteID, "gemma3:4b"); err != nil {
		t.Fatal(err)
	}
	if err := h.jobs.wait(t); err != nil {
		t.Fatal(err)
	}
	if !slices.Equal(client.think, []bool{true, true, true}) {
		t.Fatalf("think = %v", client.think)
	}
}

// otherNote creates a second note in the harness workspace.
func otherNote(t *testing.T, h *harness) int64 {
	t.Helper()
	note, err := h.service.notes.Create("Respiração", "As células liberam energia pela respiração.")
	if err != nil {
		t.Fatalf("Create() note error = %v", err)
	}
	return note.ID
}

func TestJudgeAllEmitsInitialZeroProgressBeforeChecking(t *testing.T) {
	client := &judgeClient{good: "Onde ocorre a fotossíntese?"}
	h := judgedHarness(t, client, "llama3.1:8b")
	planned := mustPlan(t, h)
	note := mustNote(t, h)
	ws, err := h.service.currentWorkspace()
	if err != nil {
		t.Fatal(err)
	}
	type step struct {
		cur, tot int
		label    string
	}
	var got []step
	_, _, err = h.service.generate(context.Background(), ws.DB(), note, "qwen3:1.7b", planned, func(cur, tot int, label string) {
		if label == "checking ENEM questions" {
			got = append(got, step{cur, tot, label})
		}
	})
	if err != nil {
		t.Fatalf("generate() error = %v", err)
	}
	want := []step{
		{0, 3, "checking ENEM questions"},
		{1, 3, "checking ENEM questions"},
		{2, 3, "checking ENEM questions"},
		{3, 3, "checking ENEM questions"},
	}
	if !slices.Equal(got, want) {
		t.Fatalf("checking progress = %+v, want %+v", got, want)
	}
}
