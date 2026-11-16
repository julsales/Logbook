package enemstudy

import (
	"context"
	"log/slog"

	"github.com/Logbook-Team/Logbook-ML/src/ml/derived"
	"github.com/Logbook-Team/Logbook-ML/src/ml/enem"
	"github.com/Logbook-Team/Logbook-ML/src/ml/validity"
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
// filter is given or the model's classifier cannot be loaded.
type Unfiltered struct{}

func (Unfiltered) Check(_ context.Context, _ enem.Question, pairs []derived.Pair) ([]Verdict, error) {
	verdicts := make([]Verdict, len(pairs))
	for i := range verdicts {
		verdicts[i] = Verdict{Decision: DecisionUnfiltered}
	}
	return verdicts, nil
}

// ModelFilter is the RF06 filter over the classifier inside the downloaded
// ENEM model. It reads the model when a check runs, so a download or removal
// takes effect without restarting. A model that cannot be read is logged and
// leaves pairs unfiltered, so a bad file never blocks the quiz.
type ModelFilter struct {
	Model    Model
	Embedder validity.Embedder
	Logger   *slog.Logger
}

func (f ModelFilter) Check(ctx context.Context, base enem.Question, pairs []derived.Pair) ([]Verdict, error) {
	if f.Model == nil || !f.Model.Installed() {
		return Unfiltered{}.Check(ctx, base, pairs)
	}
	bundle, err := f.Model.Load()
	if err != nil {
		if f.Logger != nil {
			f.Logger.Error("questao_valida classifier not loaded; ENEM questions stay unfiltered", "error", err)
		}
		return Unfiltered{}.Check(ctx, base, pairs)
	}
	return validity.NewFilter(bundle.Classifier, f.Embedder).Check(ctx, base, pairs)
}
