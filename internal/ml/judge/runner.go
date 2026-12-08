package judge

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"sync"
	"time"

	"logbook/internal/ml/derived"
	"logbook/internal/ml/enem"
	"logbook/internal/ml/validity"
)

const (
	// unloadTimeout bounds one unload request.
	unloadTimeout = 5 * time.Second
	// giveUpAfter is how many failed requests in a row, with no answer yet,
	// mean the judge cannot run, so a batch does not wait out every timeout.
	giveUpAfter = 2
)

// ErrNoAnswer means a judge model could not be reached or loaded.
var ErrNoAnswer = errors.New("the judge model did not answer")

// Client is what judging needs from Ollama (*ai.ChatClient).
type Client interface {
	CompleteJudge(ctx context.Context, modelID, system, user string, schema map[string]any) (string, error)
	UnloadModel(ctx context.Context, modelID string) error
}

// Item is one derived question to judge, with the question it came from.
type Item struct {
	Base enem.Question
	Pair derived.Pair
}

// Opinion is what one judge said about one item. Verdict is nil when the judge
// gave nothing usable.
type Opinion struct {
	Judge   string
	Verdict *Verdict
}

// Runner asks the judges one model at a time: a judge answers every item
// before the next is loaded, and the previous model is unloaded first, so two
// of them never compete for the GPU.
type Runner struct {
	Client Client
	// Timeout bounds one request (0 = none).
	Timeout time.Duration
	Logger  *slog.Logger

	// mu keeps two generation jobs from loading judges at the same time.
	mu sync.Mutex
}

// Run returns, for each item, one opinion per judge, in the order of judges.
// generator is the model that wrote the items and is loaded when Run starts.
// progress, when set, is called after each item with the requests done.
func (r *Runner) Run(ctx context.Context, judges []string, generator string, items []Item, progress func(done, total int)) ([][]Opinion, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	opinions := make([][]Opinion, len(items))
	total, done := len(items)*len(judges), 0
	loaded := generator
	// The generator stays loaded for the student's chat; a judge does not.
	defer func() {
		if loaded != generator {
			r.unload(ctx, loaded)
		}
	}()
	for _, judge := range judges {
		if judge != loaded {
			r.unload(ctx, loaded)
			loaded = judge
		}
		answered, failed := false, 0
		for i, item := range items {
			if err := ctx.Err(); err != nil {
				return nil, err
			}
			verdict, err := r.ask(ctx, judge, item)
			switch {
			case err == nil:
				answered = true
			case errors.Is(err, ErrNoAnswer):
				failed++
			}
			if ctxErr := ctx.Err(); ctxErr != nil {
				return nil, ctxErr
			}
			if !answered && failed >= giveUpAfter {
				return nil, fmt.Errorf("%w: %s", ErrNoAnswer, judge)
			}
			opinions[i] = append(opinions[i], Opinion{Judge: judge, Verdict: verdict})
			done++
			if progress != nil {
				progress(done, total)
			}
		}
		if !answered && failed > 0 {
			return nil, fmt.Errorf("%w: %s", ErrNoAnswer, judge)
		}
	}
	return opinions, nil
}

var errUnreadable = errors.New("derived question has no five alternatives or no key")

// ask returns ErrNoAnswer when the request failed and another error when there
// is nothing to judge or the reply could not be read.
func (r *Runner) ask(ctx context.Context, judge string, item Item) (*Verdict, error) {
	if len(item.Pair.Alternatives) != derived.Alternatives || item.Pair.Key == "" {
		return nil, errUnreadable
	}
	if r.Timeout > 0 {
		var cancel context.CancelFunc
		ctx, cancel = context.WithTimeout(ctx, r.Timeout)
		defer cancel()
	}
	reply, err := r.Client.CompleteJudge(ctx, judge, SystemPrompt(), UserMessage(Document(item.Base, item.Pair)), Schema())
	if err != nil {
		r.log("judge request failed", "judge", judge, "error", err)
		return nil, fmt.Errorf("%w: %w", ErrNoAnswer, err)
	}
	verdict, err := Parse(reply, item.Pair.Key, validity.CopiesBase(item.Base.Stem, item.Pair.Alternatives))
	if err != nil {
		r.log("judge reply not usable", "judge", judge)
		return nil, err
	}
	return &verdict, nil
}

// unload frees a model even when the job was canceled.
func (r *Runner) unload(ctx context.Context, modelID string) {
	if modelID == "" {
		return
	}
	ctx, cancel := context.WithTimeout(context.WithoutCancel(ctx), unloadTimeout)
	defer cancel()
	if err := r.Client.UnloadModel(ctx, modelID); err != nil {
		r.log("model unload failed", "model", modelID, "error", err)
	}
}

// log records counts and model names only, never questions or replies.
func (r *Runner) log(msg string, args ...any) {
	if r.Logger != nil {
		r.Logger.Warn(msg, args...)
	}
}
