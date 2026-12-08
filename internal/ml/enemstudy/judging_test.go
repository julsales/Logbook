package enemstudy

import (
	"context"
	"errors"
	"slices"
	"strings"
	"testing"

	"logbook/internal/ml/derived"
	"logbook/internal/ml/enem"
	"logbook/internal/ml/judge"
	"logbook/internal/ml/validity"
	"logbook/internal/quizgen"
	"logbook/internal/quizzes"
)

// scoredFilter gives the three candidates of each base question these
// P(invalid) values, with a threshold of 0.5.
type scoredFilter [3]float64

func (scoredFilter) Judge() (string, bool) { return "", false }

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
	good   string
	broken bool
	calls  []string
}

func (c *judgeClient) CompleteJudge(_ context.Context, model, _, user string, _ map[string]any) (string, error) {
	c.calls = append(c.calls, model)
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

func (c *judgeClient) UnloadModel(context.Context, string) error { return nil }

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
	h.service.SetJudging(Judging{
		Runner:    &judge.Runner{Client: client},
		Installed: func(context.Context) ([]string, error) { return installed, nil },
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
	// A llama generator cannot be judged by the classifier's llama judge.
	if status, _ := h.service.JudgeStatus(context.Background(), "llama3.2:3b"); status.Model != "qwen3:14b" {
		t.Fatalf("llama generator status = %+v", status)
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
