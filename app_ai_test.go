package main

import (
	"context"
	"errors"
	"testing"
	"time"

	appinfra "logbook/internal/app"
	"logbook/internal/generalchat"
	"logbook/internal/studyactions"
	"logbook/internal/summaries"
)

type stalledCompleter struct {
	started chan context.Context
	release chan struct{}
}

func (c *stalledCompleter) Complete(ctx context.Context, _, _, _ string) (string, error) {
	c.started <- ctx
	select {
	case <-ctx.Done():
		return "", ctx.Err()
	case <-c.release:
		return "", errors.New("test cleanup")
	}
}

func TestAIBindingsDeadlineAndLifecycleCancellation(t *testing.T) {
	actions := []struct {
		name string
		run  func(*App, int64) error
	}{
		{"summary", func(a *App, id int64) error { _, err := a.GenerateNoteSummary(id, "gemma3:4b"); return err }},
		{"summarize selection", func(a *App, id int64) error {
			_, err := a.SummarizeSelection(id, "gemma3:4b", "private selection")
			return err
		}},
		{"explain selection", func(a *App, id int64) error {
			_, err := a.ExplainSelection(id, "gemma3:4b", "private selection")
			return err
		}},
		{"draft flashcards", func(a *App, id int64) error { _, err := a.DraftFlashcards(id, "gemma3:4b", "private note"); return err }},
	}
	for _, action := range actions {
		for _, shutdown := range []bool{false, true} {
			lifecycle := "workspace close"
			if shutdown {
				lifecycle = "app shutdown"
			}
			t.Run(action.name+"/"+lifecycle, func(t *testing.T) {
				t.Setenv("XDG_CONFIG_HOME", t.TempDir())
				a := NewApp()
				path := t.TempDir() + "/workspace.sqlite3"
				a.rememberPickedPath(path)
				if _, err := a.CreateWorkspace(path, "Test"); err != nil {
					t.Fatal(err)
				}
				t.Cleanup(func() { _ = a.CloseWorkspace() })
				note, err := a.CreateNote("Test", "private body")
				if err != nil {
					t.Fatal(err)
				}
				completer := &stalledCompleter{started: make(chan context.Context, 1), release: make(chan struct{})}
				defer close(completer.release)
				a.aiStudy = appinfra.NewAIStudy(a.ops,
					summaries.NewService(a.workspaces, a.notes, completer, nil),
					studyactions.NewService(a.workspaces, a.notes, completer, nil), nil)
				done := make(chan error, 1)
				go func() { done <- action.run(a, note.ID) }()
				var ctx context.Context
				select {
				case ctx = <-completer.started:
				case <-time.After(time.Second):
					t.Fatal("binding did not call completer")
				}
				if _, ok := ctx.Deadline(); !ok {
					t.Error("AI request has no deadline")
				}
				if shutdown {
					a.shutdown(context.Background())
				} else if err := a.CloseWorkspace(); err != nil {
					t.Fatal(err)
				}
				select {
				case err := <-done:
					if !errors.Is(err, context.Canceled) {
						t.Errorf("error = %v, want context.Canceled", err)
					}
				case <-time.After(200 * time.Millisecond):
					t.Error("AI binding did not settle after lifecycle cancellation")
				}
			})
		}
	}
}

func TestGeneralChatStopsWhenWorkspaceCloses(t *testing.T) {
	t.Setenv("XDG_CONFIG_HOME", t.TempDir())
	a := NewApp()
	path := t.TempDir() + "/workspace.sqlite3"
	a.rememberPickedPath(path)
	if _, err := a.CreateWorkspace(path, "Test"); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = a.CloseWorkspace() })

	completer := &stalledCompleter{started: make(chan context.Context, 1), release: make(chan struct{})}
	defer close(completer.release)
	service := generalchat.NewService(a.workspaces, nil, completer, nil)
	service.SetJobStarter(a.ops)
	a.generalchat = service

	if _, err := a.StartGeneralChat("gemma3:4b", generalchat.ModeAsk, "What is ATP?"); err != nil {
		t.Fatal(err)
	}

	var requestCtx context.Context
	select {
	case requestCtx = <-completer.started:
	case <-time.After(time.Second):
		t.Fatal("general chat did not call completer")
	}
	if _, ok := requestCtx.Deadline(); !ok {
		t.Fatal("general chat request has no deadline")
	}

	if err := a.CloseWorkspace(); err != nil {
		t.Fatal(err)
	}
	select {
	case <-requestCtx.Done():
		if !errors.Is(requestCtx.Err(), context.Canceled) {
			t.Fatalf("request context error = %v, want context.Canceled", requestCtx.Err())
		}
	case <-time.After(200 * time.Millisecond):
		t.Fatal("general chat request survived workspace close")
	}

	if _, err := a.OpenWorkspace(path); err != nil {
		t.Fatal(err)
	}
	messages, err := a.ListGeneralChatMessages()
	if err != nil {
		t.Fatal(err)
	}
	if len(messages) != 0 {
		t.Fatalf("messages after canceled request = %d, want 0", len(messages))
	}
}
