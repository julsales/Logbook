package generalchat

import (
	"context"
	"testing"
	"time"

	"logbook/internal/steer"
)

// A general chat opened again asks which reply is still generating, so it
// can show it and let Stop cancel it. A steer replaces the reported reply.
func TestRunningReply_followsTheReplyUntilItsJobEnds(t *testing.T) {
	completer := &steeringCompleter{streamed: make(chan struct{})}
	service, _, _ := newTestService(t, &fakeRetriever{}, completer, nil)
	rec := &recordingEmit{}
	service.SetEmit(rec.record)

	if got := service.RunningReply(); got != (steer.Pending{}) {
		t.Fatalf("RunningReply() before any send = %+v, want empty", got)
	}
	firstJob, err := service.StartSend(context.Background(), "gemma3:4b", ModeAsk, "Explain photosynthesis.")
	if err != nil {
		t.Fatalf("StartSend() error = %v", err)
	}
	select {
	case <-completer.streamed:
	case <-time.After(2 * time.Second):
		t.Fatal("first completion did not stream")
	}
	if got := service.RunningReply(); got != (steer.Pending{JobID: firstJob, Message: "Explain photosynthesis."}) {
		t.Fatalf("RunningReply() = %+v, want job %q with its message", got, firstJob)
	}

	secondJob, err := service.StartSteer(context.Background(), firstJob, "gemma3:4b", ModeAsk, "Only the light reactions.")
	if err != nil {
		t.Fatalf("StartSteer() error = %v", err)
	}
	if got := service.RunningReply(); got.JobID != secondJob && got.JobID != "" {
		t.Fatalf("RunningReply() after steer = %+v, want job %q or none", got, secondJob)
	}
	waitForGeneralDone(t, rec, secondJob)
	deadline := time.Now().Add(2 * time.Second)
	for service.RunningReply() != (steer.Pending{}) {
		if time.Now().After(deadline) {
			t.Fatalf("RunningReply() after the reply ended = %+v, want empty", service.RunningReply())
		}
		time.Sleep(5 * time.Millisecond)
	}
}
