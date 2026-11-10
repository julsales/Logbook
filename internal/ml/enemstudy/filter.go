package enemstudy

import (
	"context"
	"log/slog"

	"logbook/internal/ml/derived"
	"logbook/internal/ml/enem"
	"logbook/internal/ml/validity"
)

// Decision and Verdict are the RF06 filter outcome defined by the classifier
// package; this package only consumes them.
type (
	Decision = validity.Decision
	Verdict  = validity.Verdict
)

const (
	DecisionApproved   = validity.DecisionApproved
	DecisionRejected   = validity.DecisionRejected
	DecisionUnfiltered = validity.DecisionUnfiltered
)

// Filter is the consumer-side view of the RF06 classifier. Rejected pairs never
// reach the quiz or the flashcard proposal; approved and unfiltered ones do.
// *validity.Filter implements it.
type Filter interface {
	Check(ctx context.Context, base enem.Question, pairs []derived.Pair) ([]Verdict, error)
}

// Unfiltered serves every pair, marked unfiltered. It is the fallback when no
// filter is given or the shipped classifier cannot be loaded.
type Unfiltered struct{}

func (Unfiltered) Check(_ context.Context, _ enem.Question, pairs []derived.Pair) ([]Verdict, error) {
	verdicts := make([]Verdict, len(pairs))
	for i := range verdicts {
		verdicts[i] = Verdict{Decision: DecisionUnfiltered}
	}
	return verdicts, nil
}

// ShippedFilter returns the RF06 filter over the classifier bundled with the
// build (internal/ml/validity/model). Without a bundled model every pair stays
// unfiltered. A bundled model that cannot be loaded is logged and also leaves
// pairs unfiltered, so a bad model file never blocks the quiz.
func ShippedFilter(embedder validity.Embedder, logger *slog.Logger) Filter {
	classifier, err := validity.Shipped()
	if err != nil {
		if logger != nil {
			logger.Error("questao_valida classifier not loaded; ENEM questions stay unfiltered", "error", err)
		}
		return Unfiltered{}
	}
	return validity.NewFilter(classifier, embedder)
}
