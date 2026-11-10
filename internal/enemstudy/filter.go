package enemstudy

import (
	"context"

	"logbook/internal/derived"
	"logbook/internal/enem"
)

// Decision is the RF06 filter outcome for one derived question.
type Decision string

const (
	DecisionApproved   Decision = "approved"
	DecisionRejected   Decision = "rejected"
	DecisionUnfiltered Decision = "unfiltered" // no classifier or no embeddings
)

// Verdict mirrors validity.Verdict from the RF06 contract (docs/ml/plan.md,
// "Contrato RF06 ↔ RF05"): one per derived pair, in the same order.
type Verdict struct {
	Decision Decision
	PInvalid float64 // P(invalid); 0 when Unfiltered
	Model    string  // classifier id; "" when Unfiltered
}

// Filter is the consumer-side view of the RF06 classifier. Rejected pairs never
// reach the quiz or the flashcard proposal; approved and unfiltered ones do.
type Filter interface {
	Check(ctx context.Context, base enem.Question, pairs []derived.Pair) ([]Verdict, error)
}

// Unfiltered stands in for the classifier until RF06 (LOG-17) lands: every pair
// is served, marked unfiltered.
type Unfiltered struct{}

func (Unfiltered) Check(_ context.Context, _ enem.Question, pairs []derived.Pair) ([]Verdict, error) {
	verdicts := make([]Verdict, len(pairs))
	for i := range verdicts {
		verdicts[i] = Verdict{Decision: DecisionUnfiltered}
	}
	return verdicts, nil
}
