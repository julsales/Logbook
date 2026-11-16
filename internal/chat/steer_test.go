package chat

import (
	"context"
	"strings"
	"sync"
	"testing"
	"time"

	appinfra "logbook/internal/app"
	"logbook/internal/steer"
)

type steeringCompleter struct {
	mu           sync.Mutex
	streamed     chan struct{}
	instructions []string
	documents    []string
}

func (c *steeringCompleter) Complete(context.Context, string, string, string) (string, error) {
	return "unused", nil
}

func (c *steeringCompleter) CompleteStream(ctx context.Context, _, instructions, document string, onDelta func(string)) (string, error) {
	c.mu.Lock()
	c.instructions = append(c.instructions, instructions)
	c.documents = append(c.documents, document)
	first := len(c.instructions) == 1
	c.mu.Unlock()
	if !first {
		onDelta("Steered reply.")
		return "Steered reply.", nil
	}
	onDelta("Mitochondria make")
	close(c.streamed)
	<-ctx.Done()
	return "Mitochondria make", ctx.Err()
}

func (c *steeringCompleter) docs() []string {
	c.mu.Lock()
	defer c.mu.Unlock()
	return append([]string(nil), c.documents...)
}

func (c *steeringCompleter) calls() []string {
	c.mu.Lock()
	defer c.mu.Unlock()
	return append([]string(nil), c.instructions...)
}

func TestStartSteer_interruptsInFlightSendAndCarriesPartial(t *testing.T) {
	noteService, service, _, fixture := newTestServices(t)
	completer := &steeringCompleter{streamed: make(chan struct{})}
	service.completer = completer
	rec := &recordingEmit{}
	service.SetEmit(rec.record)
	ops := appinfra.NewOperations(nil)
	ops.SetWorkspace(fixture.WorkspacePath)
	service.SetJobStarter(ops)
	t.Cleanup(ops.CancelAllAndWait)

	note, err := noteService.Create("Cells", "Mitochondria produce ATP.")
	if err != nil {
		t.Fatalf("Create() note error = %v", err)
	}
	firstJob, err := service.StartSend(context.Background(), note.ID, "gemma3:4b", ModeAsk, "Explain mitochondria.", "")
	if err != nil {
		t.Fatalf("StartSend() error = %v", err)
	}
	select {
	case <-completer.streamed:
	case <-time.After(2 * time.Second):
		t.Fatal("first completion did not stream")
	}

	secondJob, err := service.StartSteer(context.Background(), note.ID, firstJob, "gemma3:4b", ModeAsk, "Focus on ATP.", "")
	if err != nil {
		t.Fatalf("StartSteer() error = %v", err)
	}
	if secondJob == "" || secondJob == firstJob {
		t.Fatalf("StartSteer() job = %q, want a new job", secondJob)
	}
	waitForDone(t, rec, secondJob)

	calls := completer.calls()
	if len(calls) != 2 {
		t.Fatalf("completer calls = %d, want 2", len(calls))
	}
	for _, want := range []string{"Explain mitochondria.", "Focus on ATP."} {
		if !strings.Contains(calls[1], want) {
			t.Fatalf("steered instructions %q missing %q", calls[1], want)
		}
	}
	// The partial reply is model output: it belongs in the delimited document,
	// never in the trusted instructions.
	if strings.Contains(calls[1], "Mitochondria make") {
		t.Fatalf("steered instructions %q must not carry the partial reply", calls[1])
	}
	if docs := completer.docs(); len(docs) != 2 || !strings.Contains(docs[1], "Mitochondria make") {
		t.Fatalf("steered document %q must carry the partial reply", docs)
	}

	messages, err := service.ListMessages(note.ID)
	if err != nil {
		t.Fatalf("ListMessages() error = %v", err)
	}
	var bodies []string
	for _, message := range messages {
		bodies = append(bodies, message.Role+":"+message.Body)
	}
	want := []string{
		"user:Explain mitochondria.",
		"assistant:Mitochondria make\n\n" + steer.InterruptedMarker,
		"user:Focus on ATP.",
		"assistant:Steered reply.",
	}
	if strings.Join(bodies, "|") != strings.Join(want, "|") {
		t.Fatalf("transcript = %q, want %q", bodies, want)
	}
	for _, ev := range rec.snapshot() {
		if ev.name == EventError {
			t.Fatalf("steer must not emit chat errors, got %+v", ev.payload)
		}
	}
	waitForDone(t, rec, firstJob)
}

func TestStartSteer_finishedJobSendsPlainMessage(t *testing.T) {
	noteService, service, completer, fixture := newTestServices(t)
	rec := &recordingEmit{}
	service.SetEmit(rec.record)
	ops := appinfra.NewOperations(nil)
	ops.SetWorkspace(fixture.WorkspacePath)
	service.SetJobStarter(ops)
	t.Cleanup(ops.CancelAllAndWait)

	note, err := noteService.Create("Cells", "Body.")
	if err != nil {
		t.Fatalf("Create() note error = %v", err)
	}
	jobID, err := service.StartSteer(context.Background(), note.ID, "finished-job", "gemma3:4b", ModeAsk, "Hello?", "")
	if err != nil {
		t.Fatalf("StartSteer() error = %v", err)
	}
	waitForDone(t, rec, jobID)
	if !strings.HasSuffix(completer.lastInstructions, "\n\nHello?") {
		t.Fatalf("instructions = %q, want the plain message", completer.lastInstructions)
	}
}

func waitForDone(t *testing.T, rec *recordingEmit, jobID string) {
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
