package derived

import (
	"context"
	"encoding/json"
	"time"

	"logbook/internal/ml/enem"
)

// Completer sends trusted instructions plus a delimited document to a local model.
type Completer interface {
	Complete(ctx context.Context, modelID, instructions, document string) (string, error)
}

// SchemaCompleter is a Completer that can constrain the reply to a JSON
// schema, as Ollama's format does.
type SchemaCompleter interface {
	CompleteSchema(ctx context.Context, modelID, instructions, document string, schema json.RawMessage) (string, error)
}

// FormatError values for a reply that never came, as opposed to one the
// parser could not read.
const (
	FormatErrorTimeout = "timeout"
	FormatErrorModel   = "model error"
)

// ModelFailed reports whether the model gave no reply at all (an error or
// a timeout), rather than a reply in the wrong format.
func (g Generation) ModelFailed() bool {
	return g.FormatError == FormatErrorTimeout || g.FormatError == FormatErrorModel
}

// Generator asks a local model for derived questions and checks the result.
type Generator struct {
	Completer Completer
	Now       func() time.Time
	// Timeout bounds one generation (0 = none). A timed-out generation is
	// recorded as a model failure so one stalled request cannot hold the batch.
	Timeout time.Duration
}

// complete asks for the reply in ReplySchema when the completer can
// constrain it, so a small model cannot write the alternatives as one
// string or leave out the key.
func (g Generator) complete(ctx context.Context, model, document string) (string, error) {
	if constrained, ok := g.Completer.(SchemaCompleter); ok {
		return constrained.CompleteSchema(ctx, model, Instructions(), document, ReplySchema())
	}
	return g.Completer.Complete(ctx, model, Instructions(), document)
}

// Generate runs one model on one base question. A model or format failure is
// recorded in the Generation (it counts against the format metric), and so is
// hitting Timeout; only cancelling ctx and unusable base questions return an
// error.
func (g Generator) Generate(ctx context.Context, base enem.Question, split, model string) (Generation, error) {
	document, err := Document(base)
	if err != nil {
		return Generation{}, err
	}
	now := g.Now
	if now == nil {
		now = time.Now
	}

	result := Generation{BaseID: base.ID, Split: split, Area: string(base.Area), Model: model, Synthetic: true}
	callCtx := ctx
	if g.Timeout > 0 {
		var cancel context.CancelFunc
		callCtx, cancel = context.WithTimeout(ctx, g.Timeout)
		defer cancel()
	}
	started := now()
	reply, err := g.complete(callCtx, model, document)
	result.Seconds = now().Sub(started).Seconds()
	if ctxErr := ctx.Err(); ctxErr != nil {
		return Generation{}, ctxErr
	}
	if callCtx.Err() != nil {
		result.FormatError = FormatErrorTimeout
		return result, nil
	}
	if err != nil {
		result.FormatError = FormatErrorModel
		return result, nil
	}
	pairs, err := ParseReply(reply)
	if err != nil {
		result.FormatError = err.Error()
		return result, nil
	}
	result.Pairs = pairs
	result.FormatValid = true
	result.Diverse = Diverse(pairs)
	return result, nil
}
