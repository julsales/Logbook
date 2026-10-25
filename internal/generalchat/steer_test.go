package generalchat

import (
	"context"
	"strings"
	"sync"
	"testing"
	"time"

	"logbook/internal/steer"
)

type steeringCompleter struct {
	mu           sync.Mutex
	streamed     chan struct{}
	instructions []string
}

func (c *steeringCompleter) Complete(context.Context, string, string, string) (string, error) {
	return "unused", nil
}

func (c *steeringCompleter) CompleteStream(ctx context.Context, _, instructions, _ string, onDelta func(string)) (string, error) {
	c.mu.Lock()
	c.instructions = append(c.instructions, instructions)
	first := len(c.instructions) == 1
	c.mu.Unlock()
	if !first {
		onDelta("Steered reply.")
		return "Steered reply.", nil
	}
	onDelta("Photosynthesis uses")
	close(c.streamed)
	<-ctx.Done()
	return "Photosynthesis uses", ctx.Err()
}

func TestStartSteer_interruptsRunningGeneralChat(t *testing.T) {
	completer := &steeringCompleter{streamed: make(chan struct{})}
	service, _, _ := newTestService(t, &fakeRetriever{}, completer, nil)
	rec := &recordingEmit{}
	service.SetEmit(rec.record)

	firstJob, err := service.StartSend(context.Background(), "gemma3:4b", ModeAsk, "Explain photosynthesis.")
	if err != nil {
		t.Fatalf("StartSend() error = %v", err)
	}
	select {
	case <-completer.streamed:
	case <-time.After(2 * time.Second):
		t.Fatal("first completion did not stream")
	}

	secondJob, err := service.StartSteer(context.Background(), firstJob, "gemma3:4b", ModeAsk, "Only the light reactions.")
	if err != nil {
		t.Fatalf("StartSteer() error = %v", err)
	}
	waitForGeneralDone(t, rec, secondJob)

	completer.mu.Lock()
	calls := append([]string(nil), completer.instructions...)
	completer.mu.Unlock()
	if len(calls) != 2 {
		t.Fatalf("completer calls = %d, want 2", len(calls))
	}
	for _, want := range []string{"Explain photosynthesis.", "Photosynthesis uses", "Only the light reactions."} {
		if !strings.Contains(calls[1], want) {
			t.Fatalf("steered instructions %q missing %q", calls[1], want)
		}
	}

	messages, err := service.ListMessages()
	if err != nil {
		t.Fatalf("ListMessages() error = %v", err)
	}
	var bodies []string
	for _, message := range messages {
		bodies = append(bodies, message.Role+":"+message.Body)
	}
	want := []string{
		"user:Explain photosynthesis.",
		"assistant:Photosynthesis uses\n\n" + steer.InterruptedMarker,
		"user:Only the light reactions.",
		"assistant:Steered reply.",
	}
	if strings.Join(bodies, "|") != strings.Join(want, "|") {
		t.Fatalf("transcript = %q, want %q", bodies, want)
	}
	waitForGeneralDone(t, rec, firstJob)
}

func waitForGeneralDone(t *testing.T, rec *recordingEmit, jobID string) {
	t.Helper()
	deadline := time.After(2 * time.Second)
	for {
		for _, ev := range rec.snapshot() {
			if payload, ok := ev.payload.(DonePayload); ok && ev.name == EventDone && payload.JobID == jobID {
				return
			}
		}
		select {
		case <-deadline:
			t.Fatalf("timed out waiting for done of job %q", jobID)
		default:
			time.Sleep(10 * time.Millisecond)
		}
	}
}
