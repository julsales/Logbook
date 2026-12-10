package chat

import (
	"context"
	"testing"
	"time"

	appinfra "logbook/internal/app"
	"logbook/internal/flashcards"
	"logbook/internal/notes"
	"logbook/internal/quizzes"
	"logbook/internal/review"
	"logbook/internal/steer"
	"logbook/internal/studytools"
	"logbook/internal/testing/dbtest"
)

// A chat opened again asks which reply of its note is still generating, so
// it can show it and let Stop cancel it.
func TestRunningReply_reportsTheNotesReplyUntilItsJobEnds(t *testing.T) {
	noteService, service, _, fixture := newTestServices(t)
	completer := &steeringCompleter{streamed: make(chan struct{})}
	service.completer = completer
	service.SetEmit((&recordingEmit{}).record)
	ops := appinfra.NewOperations(nil)
	ops.SetWorkspace(fixture.WorkspacePath)
	service.SetJobStarter(ops)
	t.Cleanup(ops.CancelAllAndWait)

	note, err := noteService.Create("Cells", "Mitochondria produce ATP.")
	if err != nil {
		t.Fatal(err)
	}
	other, err := noteService.Create("Plants", "Chlorophyll.")
	if err != nil {
		t.Fatal(err)
	}
	if got := service.RunningReply(note.ID); got != (steer.Pending{}) {
		t.Fatalf("RunningReply() before any send = %+v, want empty", got)
	}
	jobID, err := service.StartSend(context.Background(), note.ID, "gemma3:4b", ModeAsk, "  Explain mitochondria. ", "")
	if err != nil {
		t.Fatalf("StartSend() error = %v", err)
	}
	select {
	case <-completer.streamed:
	case <-time.After(2 * time.Second):
		t.Fatal("completion did not start")
	}

	if got := service.RunningReply(note.ID); got != (steer.Pending{JobID: jobID, Message: "Explain mitochondria."}) {
		t.Fatalf("RunningReply() = %+v, want job %q with its message", got, jobID)
	}
	if got := service.RunningReply(other.ID); got != (steer.Pending{}) {
		t.Fatalf("RunningReply(other note) = %+v, want empty", got)
	}

	ops.Cancel(jobID)
	waitFor(t, func() bool { return service.RunningReply(note.ID) == steer.Pending{} })
}

func TestRunningAction_reportsTheNotesStudyToolJobUntilItEnds(t *testing.T) {
	fixture := dbtest.NewWorkspace(t)
	provider := staticWorkspaceProvider{workspace: fixture.Workspace}
	noteService := notes.NewService(provider)
	cardService := flashcards.NewService(provider, review.NewService(provider))
	tools := studytools.NewService(provider, cardService, quizzes.NewService(provider))
	service := NewService(provider, noteService, &chatCompleter{}, nil)
	service.SetTypedStudyTools(blockingStudyToolClient{}, tools)
	ops := appinfra.NewOperations(nil)
	ops.SetWorkspace(fixture.WorkspacePath)
	t.Cleanup(ops.CancelAllAndWait)
	service.SetJobStarter(ops)
	service.SetEmit((&recordingEmit{}).record)
	note, err := noteService.Create("Energy", "body")
	if err != nil {
		t.Fatal(err)
	}

	if got := service.RunningAction(note.ID); got != "" {
		t.Fatalf("RunningAction() before any action = %q, want empty", got)
	}
	jobID, err := service.StartTypedAction(context.Background(), note.ID, "qwen3:4b", ActionDraftFlashcards, "selection")
	if err != nil {
		t.Fatalf("StartTypedAction() error = %v", err)
	}
	if got := service.RunningAction(note.ID); got != jobID {
		t.Fatalf("RunningAction() = %q, want %q", got, jobID)
	}
	if got := service.RunningAction(note.ID + 1); got != "" {
		t.Fatalf("RunningAction(other note) = %q, want empty", got)
	}

	ops.Cancel(jobID)
	waitFor(t, func() bool { return service.RunningAction(note.ID) == "" })
}

func waitFor(t *testing.T, cond func() bool) {
	t.Helper()
	deadline := time.Now().Add(2 * time.Second)
	for !cond() {
		if time.Now().After(deadline) {
			t.Fatal("condition not reached")
		}
		time.Sleep(5 * time.Millisecond)
	}
}
