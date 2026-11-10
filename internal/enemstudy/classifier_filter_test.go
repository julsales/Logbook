package enemstudy

import (
	"context"
	"testing"

	"logbook/internal/derived"
	"logbook/internal/validity"
)

// answerEmbedder places the correct alternative's text on one axis and every
// other text on the other, so only an answer equal to the key is close to it.
type answerEmbedder struct{}

func (answerEmbedder) Embed(_ context.Context, _ string, texts []string) ([][]float32, error) {
	vectors := make([][]float32, len(texts))
	for i, text := range texts {
		vectors[i] = []float32{0, 1}
		if text == "Fotossíntese" {
			vectors[i] = []float32{1, 0}
		}
	}
	return vectors, nil
}

// answerKeyClassifier rejects a pair whose answer is far from the answer key
// (feature 1, cos_answer_correct).
func answerKeyClassifier() *validity.Classifier {
	return &validity.Classifier{
		Family: "decision_tree", Params: "test", Threshold: 0.5, FeatureNames: validity.FeatureNames,
		Tree: &validity.Tree{Root: &validity.TreeNode{Feature: 1, Threshold: 0.5, Left: &validity.TreeNode{Proba: 0.9}, Right: &validity.TreeNode{Proba: 0.1}}},
	}
}

func TestClassifierFilterKeepsRejectedQuestionsOutOfQuizAndFlashcards(t *testing.T) {
	h := newHarness(t, validReply, validity.NewFilter(answerKeyClassifier(), answerEmbedder{}))
	h.generate(t)

	usable, err := h.service.ListUsable(h.noteID)
	if err != nil {
		t.Fatalf("ListUsable() error = %v", err)
	}
	if len(usable) != 1 {
		t.Fatalf("usable = %d questions, want only the one whose answer matches the key", len(usable))
	}
	got := usable[0]
	if got.Answer != "Fotossíntese" || got.FilterDecision != DecisionApproved || got.FilterModel != "decision_tree test" || got.PInvalid == nil || *got.PInvalid != 0.1 {
		t.Fatalf("usable question = %+v", got)
	}
	quiz, err := h.service.StartQuiz(h.noteID)
	if err != nil {
		t.Fatalf("StartQuiz() error = %v", err)
	}
	if len(quiz.Questions) != 1 {
		t.Fatalf("quiz serves %d questions, want 1", len(quiz.Questions))
	}
	var rejected int
	if err := h.fixture.DB().QueryRow(`SELECT COUNT(*) FROM enem_derived_questions WHERE filter_decision = 'rejected'`).Scan(&rejected); err != nil {
		t.Fatal(err)
	}
	if rejected != 2 {
		t.Fatalf("stored %d rejected questions, want 2 kept for audit", rejected)
	}
}

func TestShippedFilterLeavesPairsUnfilteredUntilAModelShips(t *testing.T) {
	classifier, err := validity.Shipped()
	if err != nil {
		t.Fatalf("Shipped() error = %v", err)
	}
	if classifier != nil {
		t.Skip("a classifier ships with this build")
	}
	verdicts, err := ShippedFilter(answerEmbedder{}, nil).Check(context.Background(), baseQuestion, []derived.Pair{{Question: "q", Answer: "a"}})
	if err != nil {
		t.Fatalf("Check() error = %v", err)
	}
	if len(verdicts) != 1 || verdicts[0].Decision != DecisionUnfiltered {
		t.Fatalf("verdicts = %+v, want one unfiltered", verdicts)
	}
}
