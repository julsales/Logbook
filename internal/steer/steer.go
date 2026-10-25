package steer

import (
	"context"
	"strings"
	"sync"
)

const InterruptedMarker = "_(interrupted)_"

type Completer interface {
	Complete(ctx context.Context, modelID, instructions, document string) (string, error)
}

type StreamCompleter interface {
	CompleteStream(ctx context.Context, modelID, instructions, document string, onDelta func(string)) (string, error)
}

type Run struct {
	message string
	cancel  context.CancelFunc
	done    chan struct{}
	mu      sync.Mutex
	partial strings.Builder
	steered bool
}

func (r *Run) Partial() string {
	if r == nil {
		return ""
	}
	r.mu.Lock()
	defer r.mu.Unlock()
	return r.partial.String()
}

func (r *Run) Steered() bool {
	if r == nil {
		return false
	}
	r.mu.Lock()
	defer r.mu.Unlock()
	return r.steered
}

func (r *Run) append(delta string) {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.partial.WriteString(delta)
}

func (r *Run) steer() (string, string) {
	r.mu.Lock()
	r.steered = true
	r.mu.Unlock()
	r.cancel()
	<-r.done
	return r.message, r.Partial()
}

type Registry struct {
	mu   sync.Mutex
	runs map[string]*Run
}

func (g *Registry) Begin(jobID, message string, cancel context.CancelFunc) *Run {
	run := &Run{message: message, cancel: cancel, done: make(chan struct{})}
	g.mu.Lock()
	defer g.mu.Unlock()
	if g.runs == nil {
		g.runs = map[string]*Run{}
	}
	g.runs[jobID] = run
	return run
}

func (g *Registry) End(jobID string) {
	g.mu.Lock()
	run := g.runs[jobID]
	delete(g.runs, jobID)
	g.mu.Unlock()
	if run != nil {
		close(run.done)
	}
}

func (g *Registry) Interrupt(jobID, message string) (string, bool) {
	g.mu.Lock()
	run := g.runs[jobID]
	g.mu.Unlock()
	if run == nil {
		return "", false
	}
	original, partial := run.steer()
	return Continuation(original, partial, message), true
}

func Complete(ctx context.Context, completer Completer, run *Run, modelID, instructions, document string) (string, error) {
	streamer, ok := completer.(StreamCompleter)
	if !ok || run == nil {
		return completer.Complete(ctx, modelID, instructions, document)
	}
	return streamer.CompleteStream(ctx, modelID, instructions, document, run.append)
}

func Continuation(original, partial, message string) string {
	var b strings.Builder
	b.WriteString("Earlier request: ")
	b.WriteString(original)
	if partial = strings.TrimSpace(partial); partial != "" {
		b.WriteString("\n\nYour interrupted partial answer:\n")
		b.WriteString(partial)
	}
	b.WriteString("\n\nThe user interrupted with a new instruction: ")
	b.WriteString(message)
	b.WriteString("\n\nContinue from the partial answer, following the new instruction.")
	return b.String()
}

func Superseded(partial string) string {
	if partial = strings.TrimSpace(partial); partial == "" {
		return InterruptedMarker
	}
	return partial + "\n\n" + InterruptedMarker
}
