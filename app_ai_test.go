package main

import (
	"context"
	"errors"
	"testing"
	"time"

	appinfra "logbook/internal/app"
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
