package enemstudy

import (
	"context"
	"fmt"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"logbook/internal/ml/derived"
)

// countingJobs runs every job in the background with its own id.
type countingJobs struct {
	started atomic.Int32
	done    chan error
}

func (j *countingJobs) Start(_, _ string, run func(context.Context, func(int, int, string)) (string, error)) (string, error) {
	n := j.started.Add(1)
	go func() {
		_, err := run(context.Background(), func(int, int, string) {})
		j.done <- err
	}()
	return fmt.Sprintf("job-%d", n), nil
}

// gatedCompleter holds every reply until release is closed.
type gatedCompleter struct {
	reply   string
	calls   atomic.Int32
	entered chan struct{}
	once    sync.Once
	release chan struct{}
}

func (g *gatedCompleter) Complete(ctx context.Context, _, _, _ string) (string, error) {
	g.calls.Add(1)
	g.once.Do(func() { close(g.entered) })
	select {
	case <-g.release:
		return g.reply, nil
	case <-ctx.Done():
		return "", ctx.Err()
	}
}

func gatedHarness(t *testing.T) (*harness, *countingJobs, *gatedCompleter) {
	t.Helper()
	h := newHarness(t, validReply, rejectSecond{})
	completer := &gatedCompleter{reply: validReply, entered: make(chan struct{}), release: make(chan struct{})}
	h.service.generator = derived.Generator{Completer: completer}
	jobs := &countingJobs{done: make(chan error, 4)}
	h.service.SetJobStarter(jobs)
	return h, jobs, completer
}

func waitJob(t *testing.T, jobs *countingJobs) {
	t.Helper()
	select {
	case err := <-jobs.done:
		if err != nil {
			t.Fatalf("job error = %v", err)
		}
	case <-time.After(10 * time.Second):
		t.Fatal("job did not finish")
	}
}

func TestStartingAGenerationTwiceForANoteJoinsTheRunningOne(t *testing.T) {
	h, jobs, completer := gatedHarness(t)
	first, err := h.service.StartGeneration(h.noteID, "qwen3:1.7b")
	if err != nil {
		t.Fatalf("StartGeneration() error = %v", err)
	}
	<-completer.entered
	if got := h.service.RunningGeneration(h.noteID); got != first {
		t.Fatalf("RunningGeneration() = %q, want %q", got, first)
	}
	second, err := h.service.StartGeneration(h.noteID, "qwen3:1.7b")
	if err != nil {
		t.Fatalf("second StartGeneration() error = %v", err)
	}
	if second != first {
		t.Fatalf("second StartGeneration() = %q, want the running job %q", second, first)
	}
	if got := jobs.started.Load(); got != 1 {
		t.Fatalf("jobs started = %d, want 1", got)
	}
	close(completer.release)
	waitJob(t, jobs)
	if got := h.service.RunningGeneration(h.noteID); got != "" {
		t.Fatalf("RunningGeneration() after the job = %q, want none", got)
	}
}

func TestAFinishedGenerationCanBeStartedAgain(t *testing.T) {
	h, jobs, completer := gatedHarness(t)
	close(completer.release)
	for range 2 {
		if _, err := h.service.StartGeneration(h.noteID, "qwen3:1.7b"); err != nil {
			t.Fatalf("StartGeneration() error = %v", err)
		}
		waitJob(t, jobs)
	}
	if got := jobs.started.Load(); got != 2 {
		t.Fatalf("jobs started = %d, want 2", got)
	}
}

// stringAlternativesReply is how gemma3:4b answers: the five alternatives
// in one string instead of a list, which the parser cannot read.
const stringAlternativesReply = `[{"pergunta":"Qual processo produz O2 nas plantas?","alternativas":"A) Fotossíntese B) Respiração C) Fermentação D) Transpiração E) Osmose","correta":"A"}]`

func TestAnUnreadableReplyServesTheOriginalQuestion(t *testing.T) {
	h := newHarness(t, stringAlternativesReply, rejectSecond{})
	h.generate(t)
	done := h.done(t)
	if done.Stored != 1 || done.Originals != 1 || done.Failed != 1 {
		t.Fatalf("done = %+v, want the original question served and the reply counted as failed", done)
	}
	usable, err := h.service.ListUsable(h.noteID)
	if err != nil {
		t.Fatalf("ListUsable() error = %v", err)
	}
	if len(usable) != 1 || usable[0].Synthetic || usable[0].Question != baseQuestion.Stem {
		t.Fatalf("usable = %+v, want the original ENEM question", usable)
	}
}
