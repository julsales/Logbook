package validity

import (
	"context"
	"slices"

	"logbook/internal/ml/derived"
	"logbook/internal/ml/enem"
)

// Decision is the RF06 filter outcome stored with each derived question.
type Decision string

const (
	DecisionApproved   Decision = "approved"
	DecisionRejected   Decision = "rejected"
	DecisionUnfiltered Decision = "unfiltered" // no classifier or no embeddings
)

// Verdict is the filter result for one derived pair.
type Verdict struct {
	Decision Decision
	PInvalid float64 // P(invalid); 0 when Unfiltered
	Model    string  // classifier "family params"; "" when Unfiltered
}

// Filter drops derived questions the exported classifier marks invalid
// before they reach the quiz or become flashcards (RF06).
type Filter struct {
	classifier *Classifier
	embedder   Embedder
}

// NewFilter returns a filter; a nil classifier leaves every pair Unfiltered.
func NewFilter(classifier *Classifier, embedder Embedder) *Filter {
	return &Filter{classifier: classifier, embedder: embedder}
}

// ForJudge is the filter whose classifier was fitted on one judge's verdicts.
// Weights and calibration belong to that judge, so it only scores them.
type ForJudge struct {
	Model     string // the judge's Ollama id
	Reasoning bool   // the judge reasons before answering
	Blind     bool   // the judge solves without seeing the generator's key
	Filter    *Filter
}

// Judges lists the judge this filter scores the verdicts of; empty when the
// classifier reads no judge.
func (f *Filter) Judges() []ForJudge {
	if f.classifier == nil || !f.classifier.NeedsJudge() || f.classifier.Judge == nil {
		return nil
	}
	spec := f.classifier.Judge
	return []ForJudge{{Model: spec.Ollama, Reasoning: spec.Reasoning != nil && *spec.Reasoning, Blind: spec.Blind, Filter: f}}
}

// Check returns one verdict per pair, in the order of pairs. A missing
// classifier or a failed embedding leaves every pair Unfiltered so the quiz
// is never blocked; only context cancellation returns an error. judged holds
// the judge features of each pair, in the same order; a model that reads them
// leaves a pair without them Unfiltered.
func (f *Filter) Check(ctx context.Context, base enem.Question, pairs []derived.Pair, judged ...map[string]float64) ([]Verdict, error) {
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	verdicts := make([]Verdict, len(pairs))
	for i := range verdicts {
		verdicts[i].Decision = DecisionUnfiltered
	}
	if f.classifier == nil || f.classifier.model() == nil || len(pairs) == 0 {
		return verdicts, nil
	}
	var features [][]float64
	if f.classifier.NeedsEmbeddings() {
		if f.embedder == nil {
			return verdicts, nil
		}
		var err error
		features, err = PairFeatures(ctx, f.embedder, base, pairs)
		if err != nil {
			if ctxErr := ctx.Err(); ctxErr != nil {
				return nil, ctxErr
			}
			return verdicts, nil
		}
	} else {
		features = make([][]float64, len(pairs))
		for i := range features {
			features[i] = make([]float64, len(FeatureNames))
		}
	}
	model := f.classifier.ID()
	for i, x := range features {
		var opinion map[string]float64
		if i < len(judged) {
			opinion = judged[i]
		}
		if !f.classifier.judgedAll(opinion) {
			continue
		}
		if f.classifier.NeedsLexical() {
			// A pair the lexical features cannot read (no alternatives or key) stays
			// unfiltered: the quiz is never blocked by a question the model cannot score.
			lexical, err := LexicalFeatures(base, pairs[i])
			if err != nil {
				continue
			}
			x = slices.Concat(x, lexical)
		}
		invalid, p := f.classifier.Invalid(f.classifier.vector(x, opinion))
		verdicts[i] = Verdict{Decision: DecisionApproved, PInvalid: p, Model: model}
		if invalid {
			verdicts[i].Decision = DecisionRejected
		}
	}
	return verdicts, nil
}
