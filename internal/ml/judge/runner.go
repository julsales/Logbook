package judge

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"log/slog"
	"sync"
	"time"

	"logbook/internal/ai"
	"logbook/internal/ml/derived"
	"logbook/internal/ml/enem"
	"logbook/internal/ml/validity"
)

const (
	// unloadTimeout bounds freeing one model.
	unloadTimeout = 30 * time.Second
	// giveUpAfter is how many failed requests in a row, with no answer yet,
	// mean the judge cannot run, so a batch does not wait out every timeout.
	giveUpAfter = 2
)

var (
	// ErrNoAnswer means a judge model could not be reached or loaded.
	ErrNoAnswer = errors.New("the judge model did not answer")
	// ErrNotFreed means a model stayed in memory, so the next one was not loaded.
	ErrNotFreed = errors.New("could not free the memory for the judge model")
)

// Client is what judging needs from Ollama (*ai.ChatClient).
type Client interface {
	CompleteJudge(ctx context.Context, modelID, system, user string, schema json.RawMessage, think bool) (string, error)
	// UnloadModel returns once the model is no longer in memory.
	UnloadModel(ctx context.Context, modelID string) error
}

// Item is one derived question to judge, with the question it came from.
type Item struct {
	Base enem.Question
	Pair derived.Pair
}

// Judgeable reports whether a pair has what the judge reads: five
// alternatives and a key.
func Judgeable(pair derived.Pair) bool {
	return len(pair.Alternatives) == derived.Alternatives && pair.Key != ""
}

// Runner asks the judge with one model in memory at a time: the generator is
// confirmed gone before the judge is loaded, and the judge is unloaded after
// its last item.
type Runner struct {
	Client Client
	// Timeout bounds one request (0 = none).
	Timeout time.Duration
	Logger  *slog.Logger

	// turn keeps two generation jobs from loading judges at the same time,
	// while still letting a waiting job cancel immediately on ctx.Done().
	once sync.Once
	turn chan struct{}
}

func (r *Runner) acquire(ctx context.Context) error {
	r.once.Do(func() { r.turn = make(chan struct{}, 1) })
	select {
	case r.turn <- struct{}{}:
		return nil
	case <-ctx.Done():
		return ctx.Err()
	}
}

func (r *Runner) releaseTurn() { <-r.turn }

// Run returns the verdict of judge on each item, nil where it gave nothing
// usable. reasoning and blind match how the classifier's training ran the judge.
// generator is the model that wrote the items and is loaded when Run starts.
// progress, when set, is called after each item.
func (r *Runner) Run(ctx context.Context, judge string, reasoning, blind bool, generator string, items []Item, progress func(done, total int)) ([]*Verdict, error) {
	if err := r.acquire(ctx); err != nil {
		return nil, err
	}
	defer r.releaseTurn()
	if judge != generator {
		if err := r.Release(ctx, generator); err != nil {
			return nil, err
		}
	}
	defer func() { _ = r.Release(ctx, judge) }()
	verdicts := make([]*Verdict, len(items))
	answered, failed := false, 0
	for i, item := range items {
		if err := ctx.Err(); err != nil {
			return nil, err
		}
		verdict, err := r.ask(ctx, judge, reasoning, blind, item)
		if ctxErr := ctx.Err(); ctxErr != nil {
			return nil, ctxErr
		}
		// Every other request would answer the same way.
		if errors.Is(err, ai.ErrNoReasoning) {
			return nil, err
		}
		switch {
		case err == nil:
			answered = true
		case errors.Is(err, ErrNoAnswer):
			failed++
		}
		if !answered && failed >= giveUpAfter {
			break
		}
		verdicts[i] = verdict
		if progress != nil {
			progress(i+1, len(items))
		}
	}
	if !answered && failed > 0 {
		return nil, fmt.Errorf("%w: %s", ErrNoAnswer, judge)
	}
	return verdicts, nil
}

var errUnreadable = errors.New("derived question has no five alternatives or no key")

// ask returns ErrNoAnswer when the request failed and another error when there
// is nothing to judge or the reply could not be read.
func (r *Runner) ask(ctx context.Context, judge string, reasoning, blind bool, item Item) (*Verdict, error) {
	if !Judgeable(item.Pair) {
		return nil, errUnreadable
	}
	if r.Timeout > 0 {
		var cancel context.CancelFunc
		ctx, cancel = context.WithTimeout(ctx, r.Timeout)
		defer cancel()
	}
	// Every item the training judged had this style, written by the Logbook-ML
	// generator; the app's generator does not apply it.
	shown := item.Pair
	shown.Alternatives = validity.TrainingStyle(item.Pair.Alternatives)
	var (
		reply string
		err   error
	)
	if blind {
		reply, err = r.Client.CompleteJudge(ctx, judge, SystemPrompt(), BlindUserMessage(BlindDocument(item.Base, shown)), BlindSchema(), reasoning)
	} else {
		reply, err = r.Client.CompleteJudge(ctx, judge, SystemPrompt(), UserMessage(Document(item.Base, shown)), Schema(), reasoning)
	}
	if err != nil {
		r.log("judge request failed", "judge", judge, "error", err)
		if errors.Is(err, ai.ErrNoReasoning) {
			return nil, err
		}
		return nil, fmt.Errorf("%w: %w", ErrNoAnswer, err)
	}
	copied := validity.CopiesBase(item.Base.Stem, item.Pair.Alternatives)
	var verdict Verdict
	if blind {
		verdict, err = ParseBlind(reply, item.Pair.Key, copied)
	} else {
		verdict, err = Parse(reply, item.Pair.Key, copied)
	}
	if err != nil {
		r.log("judge reply not usable", "judge", judge)
		return nil, err
	}
	return &verdict, nil
}

// Release frees the models, even when the job was canceled. It returns
// ErrNotFreed when one of them stays in memory, and the underlying error when
// Ollama could not be asked.
func (r *Runner) Release(ctx context.Context, modelIDs ...string) error {
	var failed error
	for _, modelID := range modelIDs {
		unloadCtx, cancel := context.WithTimeout(context.WithoutCancel(ctx), unloadTimeout)
		err := r.Client.UnloadModel(unloadCtx, modelID)
		cancel()
		if err == nil {
			continue
		}
		r.log("model unload failed", "model", modelID, "error", err)
		if errors.Is(err, ai.ErrStillLoaded) {
			failed = fmt.Errorf("%w: %s", ErrNotFreed, modelID)
		} else if failed == nil {
			failed = fmt.Errorf("unload %s: %w", modelID, err)
		}
	}
	return failed
}

// log records counts and model names only, never questions or replies.
func (r *Runner) log(msg string, args ...any) {
	if r.Logger != nil {
		r.Logger.Warn(msg, args...)
	}
}
