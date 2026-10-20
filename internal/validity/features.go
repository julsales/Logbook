// Package validity is the questao_valida classifier of the ML track (RF04):
// features from the retrieval submodel's embeddings, Logistic Regression,
// KNN, and Decision Tree models, two baselines, grouped cross-validation,
// and the metrics in specs/features/ml-track.md. The positive class is
// "invalid", because the app uses the classifier to discard questions.
package validity

import (
	"strings"
	"unicode"

	"logbook/internal/embedding"
)

// FeatureNames documents the feature vector order.
var FeatureNames = []string{
	"cos_question_stem",          // derived question vs base stem: same content
	"cos_answer_correct",         // derived answer vs correct alternative: consistency with the key
	"cos_answer_best_wrong",      // derived answer vs closest wrong alternative: contradiction risk
	"margin_correct_minus_wrong", // positive when the answer sits closer to the key than to any distractor
	"cos_pair_base",              // question+answer vs stem+correct alternative
	"cos_question_answer",        // a question that restates its own answer is not standalone
	"log_question_words",
	"log_answer_words",
}

// Texts are the embeddings one derived question is scored from.
type Texts struct {
	Question     []float32
	Answer       []float32
	Pair         []float32
	Stem         []float32
	Correct      []float32
	BasePair     []float32
	Wrong        [][]float32
	QuestionText string
	AnswerText   string
}

// Features turns embeddings and texts into the feature vector.
func Features(t Texts) []float64 {
	bestWrong := -1.0
	for _, wrong := range t.Wrong {
		bestWrong = max(bestWrong, embedding.Cosine(t.Answer, wrong))
	}
	if len(t.Wrong) == 0 {
		bestWrong = 0
	}
	correct := embedding.Cosine(t.Answer, t.Correct)
	return []float64{
		embedding.Cosine(t.Question, t.Stem),
		correct,
		bestWrong,
		correct - bestWrong,
		embedding.Cosine(t.Pair, t.BasePair),
		embedding.Cosine(t.Question, t.Answer),
		logWords(t.QuestionText),
		logWords(t.AnswerText),
	}
}

func logWords(text string) float64 {
	n := len(strings.FieldsFunc(text, func(r rune) bool { return !unicode.IsLetter(r) && !unicode.IsDigit(r) }))
	return ln1p(float64(n))
}
