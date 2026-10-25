package steer

import (
	"context"
	"errors"
	"strings"
	"testing"
	"time"
)

type streamingCompleter struct {
	deltas []string
}

func (c streamingCompleter) Complete(context.Context, string, string, string) (string, error) {
	return "plain", nil
}

func (c streamingCompleter) CompleteStream(ctx context.Context, _, _, _ string, onDelta func(string)) (string, error) {
	for _, delta := range c.deltas {
		onDelta(delta)
	}
	<-ctx.Done()
	return strings.Join(c.deltas, ""), ctx.Err()
}

type plainCompleter struct{}

func (plainCompleter) Complete(context.Context, string, string, string) (string, error) {
	return "plain", nil
}

func TestInterrupt_withoutRunReturnsNoContinuation(t *testing.T) {
	t.Parallel()

	var registry Registry
	if prompt, ok := registry.Interrupt("missing", "new"); ok || prompt != "" {
		t.Fatalf("Interrupt() = %q, %v; want empty, false", prompt, ok)
	}
}

func TestInterrupt_cancelsRunWaitsForEndAndCarriesPartial(t *testing.T) {
	t.Parallel()

	var registry Registry
	ctx, cancel := context.WithCancel(context.Background())
	run := registry.Begin("job", "Explain mitochondria.", cancel)
	ended := make(chan struct{})
	go func() {
		defer close(ended)
		defer registry.End("job")
		reply, err := Complete(ctx, streamingCompleter{deltas: []string{"Mitochondria ", "make"}}, run, "m", "i", "d")
		if !errors.Is(err, context.Canceled) || reply != "Mitochondria make" {
			t.Errorf("Complete() = %q, %v", reply, err)
		}
		if !run.Steered() {
			t.Error("run must be marked steered before cancellation")
		}
	}()

	waitForPartial(t, run, "Mitochondria make")
	prompt, ok := registry.Interrupt("job", "Focus on ATP.")
	if !ok {
		t.Fatal("Interrupt() ok = false, want true")
	}
	select {
	case <-ended:
	default:
		t.Fatal("Interrupt() returned before the interrupted run ended")
	}
	for _, want := range []string{"Explain mitochondria.", "Mitochondria make", "Focus on ATP."} {
		if !strings.Contains(prompt, want) {
			t.Fatalf("continuation %q missing %q", prompt, want)
		}
	}
	if _, ok := registry.Interrupt("job", "again"); ok {
		t.Fatal("ended run must not be interrupted twice")
	}
}

func TestComplete_fallsBackToPlainCompleter(t *testing.T) {
	t.Parallel()

	var registry Registry
	run := registry.Begin("job", "q", func() {})
	reply, err := Complete(context.Background(), plainCompleter{}, run, "m", "i", "d")
	if err != nil || reply != "plain" {
		t.Fatalf("Complete() = %q, %v", reply, err)
	}
}

func TestSuperseded_marksInterruptedReply(t *testing.T) {
	t.Parallel()

	if got := Superseded("Partial answer.  "); got != "Partial answer.\n\n"+InterruptedMarker {
		t.Fatalf("Superseded() = %q", got)
	}
	if got := Superseded(" "); got != InterruptedMarker {
		t.Fatalf("Superseded(empty) = %q", got)
	}
}

func waitForPartial(t *testing.T, run *Run, want string) {
	t.Helper()
	deadline := time.Now().Add(2 * time.Second)
	for run.Partial() != want {
		if time.Now().After(deadline) {
			t.Fatalf("partial = %q, want %q", run.Partial(), want)
		}
		time.Sleep(5 * time.Millisecond)
	}
}
