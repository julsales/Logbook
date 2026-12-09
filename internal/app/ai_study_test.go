package app

import (
	"context"
	"errors"
	"fmt"
	"io"
	"net"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"logbook/internal/ai"
	"logbook/internal/notes"
	"logbook/internal/studyactions"
	"logbook/internal/summaries"
	"logbook/internal/testing/dbtest"
	"logbook/internal/workspace"
)

type studyWorkspace struct{ value *workspace.Workspace }

func (w studyWorkspace) Current() (*workspace.Workspace, error) { return w.value, nil }

type studyCompleter func(context.Context, string, string, string) (string, error)

func (f studyCompleter) Complete(ctx context.Context, model, instructions, document string) (string, error) {
	return f(ctx, model, instructions, document)
}

// instructionCompleter adapts *ai.ChatClient to the domain Completer interface.
type instructionCompleter struct{ client *ai.ChatClient }

func (c instructionCompleter) Complete(ctx context.Context, modelID, instructions, document string) (string, error) {
	return c.client.CompleteWithInstructions(ctx, modelID, instructions, document)
}

func TestAIStudyResultsProgressAndPrivacy(t *testing.T) {
	actions := []struct {
		phase string
		run   func(*AIStudy, int64) (string, error)
	}{
		{"generate_summary", func(a *AIStudy, id int64) (string, error) {
			v, e := a.GenerateNoteSummary(id, "gemma3:4b")
			return v.Markdown, e
		}},
		{"summarize_selection", func(a *AIStudy, id int64) (string, error) {
			v, e := a.SummarizeSelection(id, "gemma3:4b", "private selection")
			return v.Markdown, e
		}},
		{"explain_selection", func(a *AIStudy, id int64) (string, error) {
			v, e := a.ExplainSelection(id, "gemma3:4b", "private selection")
			return v.Markdown, e
		}},
		{"draft_flashcards", func(a *AIStudy, id int64) (string, error) {
			v, e := a.DraftFlashcards(id, "gemma3:4b", "private body")
			return v.Markdown, e
		}},
	}
	secretErr := errors.New("private body private selection private prompt private response")
	for _, action := range actions {
		for _, outcome := range []string{"success", "error", "deadline", "cancel"} {
			t.Run(action.phase+"/"+outcome, func(t *testing.T) {
				fixture := dbtest.NewWorkspace(t)
				provider := studyWorkspace{fixture.Workspace}
				noteService := notes.NewService(provider)
				note, err := noteService.Create("Note", "private body")
				if err != nil {
					t.Fatal(err)
				}
				terminals := make(chan OperationEvent, 1)
				progress := make(chan map[string]string, 2)
				ops := NewOperations(func(_ string, event OperationEvent) {
					if event.Terminal {
						terminals <- event
					}
				})
				ops.SetWorkspace("workspace")
				var called int
				completer := studyCompleter(func(ctx context.Context, _, instructions, document string) (string, error) {
					called++
					if instructions == "" {
						t.Error("missing instructions")
					}
					if document == "" {
						t.Error("missing document")
					}
					if _, ok := ctx.Deadline(); !ok {
						t.Error("missing deadline")
					}
					switch outcome {
					case "error":
						return "", secretErr
					case "deadline":
						<-ctx.Done()
						return "", ctx.Err()
					case "cancel":
						ops.mu.Lock()
						for _, job := range ops.jobs {
							job.cancel()
						}
						ops.mu.Unlock()
						<-ctx.Done()
						return "", ctx.Err()
					default:
						return "private response", nil
					}
				})
				coordinator := NewAIStudy(ops, summaries.NewService(provider, noteService, completer, nil), studyactions.NewService(provider, noteService, completer, nil), func(_ string, payload any) { progress <- payload.(map[string]string) })
				if coordinator.timeout != AIRequestTimeout || AIRequestTimeout < 4*time.Minute {
					t.Fatalf("production timeout = %v, want at least 4m", AIRequestTimeout)
				}
				if outcome == "deadline" {
					coordinator.timeout = 20 * time.Millisecond
				}
				value, err := action.run(coordinator, note.ID)
				wantErr := map[string]error{"error": secretErr, "deadline": context.DeadlineExceeded, "cancel": context.Canceled}[outcome]
				if !errors.Is(err, wantErr) {
					t.Fatalf("error = %v, want %v", err, wantErr)
				}
				if called != 1 {
					t.Fatalf("calls = %d", called)
				}
				if outcome == "success" && value != "private response" {
					t.Fatalf("value = %q", value)
				}
				if outcome != "success" {
					for _, table := range []string{"note_summaries", "ai_study_artifacts", "flashcards"} {
						var count int
						if err := fixture.DB().QueryRow("SELECT COUNT(*) FROM " + table).Scan(&count); err != nil {
							t.Fatal(err)
						}
						if count != 0 {
							t.Errorf("%s has %d rows after failure", table, count)
						}
					}
				}
				var terminal OperationEvent
				select {
				case terminal = <-terminals:
				case <-time.After(time.Second):
					t.Fatal("no terminal event")
				}
				wantStatus := StatusError
				if outcome == "success" {
					wantStatus = StatusSuccess
				}
				if outcome == "cancel" {
					wantStatus = StatusCanceled
				}
				if terminal.Status != wantStatus {
					t.Errorf("status = %s, want %s", terminal.Status, wantStatus)
				}
				first, last := <-progress, <-progress
				wantProgress := "error"
				if outcome == "success" {
					wantProgress = "done"
				}
				if first["phase"] != action.phase || first["status"] != "started" || last["phase"] != action.phase || last["status"] != wantProgress {
					t.Errorf("progress = %v %v", first, last)
				}
				if strings.Contains(fmt.Sprint(terminal, first, last), "private") {
					t.Fatal("events leaked completer input/output/error")
				}
				ops.CancelAllAndWait()
			})
		}
	}
}

func TestAIStudyDeadlineStopsStalledHTTP(t *testing.T) {
	for _, stage := range []string{"connect", "preflight", "headers", "body"} {
		t.Run(stage, func(t *testing.T) {
			reached := make(chan struct{}, 2)
			release := make(chan struct{})
			server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				_, _ = io.Copy(io.Discard, r.Body)
				if r.URL.Path == "/api/tags" && stage != "preflight" {
					_, _ = w.Write([]byte(`{"models":[]}`))
					return
				}
				if stage == "body" {
					w.WriteHeader(http.StatusOK)
					w.(http.Flusher).Flush()
				}
				reached <- struct{}{}
				select {
				case <-r.Context().Done():
				case <-release:
				}
			}))
			defer func() { close(release); server.Close() }()
			client := &http.Client{}
			if stage == "connect" {
				client.Transport = &http.Transport{DialContext: func(ctx context.Context, _, _ string) (net.Conn, error) {
					reached <- struct{}{}
					<-ctx.Done()
					return nil, ctx.Err()
				}}
			}
			fixture := dbtest.NewWorkspace(t)
			provider := studyWorkspace{fixture.Workspace}
			noteService := notes.NewService(provider)
			note, err := noteService.Create("Note", "private body")
			if err != nil {
				t.Fatal(err)
			}
			ops := NewOperations(nil)
			ops.SetWorkspace("workspace")
			defer ops.CancelAllAndWait()
			completer := &ai.ChatClient{CompletionsURL: server.URL + "/v1/chat/completions", HTTPClient: client}
			coordinator := NewAIStudy(ops, summaries.NewService(provider, noteService, instructionCompleter{completer}, nil), nil, nil)
			// Timeout covers SQLite note load plus stalled HTTP. 100ms expired on loaded
			// CI before Dial, so http.Client returned DeadlineExceeded without connecting.
			coordinator.timeout = 500 * time.Millisecond
			start := time.Now()
			_, err = coordinator.GenerateNoteSummary(note.ID, "gemma3:4b")
			if !errors.Is(err, context.DeadlineExceeded) {
				t.Fatalf("error = %v", err)
			}
			if time.Since(start) > 2*time.Second {
				t.Fatal("HTTP did not settle promptly")
			}
			select {
			case <-reached:
			default:
				t.Fatal("test did not reach stalled phase")
			}
		})
	}
}

func TestAIStudyMissingServices(t *testing.T) {
	var coordinator *AIStudy
	if _, err := coordinator.GetNoteSummary(1); err == nil {
		t.Fatal("missing service accepted")
	}
	if _, err := coordinator.UpdateNoteSummary(1, "text"); err == nil {
		t.Fatal("missing service accepted")
	}
	if _, err := coordinator.GenerateNoteSummary(1, "gemma3:4b"); err == nil {
		t.Fatal("missing service accepted")
	}
	if _, err := coordinator.SummarizeSelection(1, "gemma3:4b", "text"); err == nil {
		t.Fatal("missing service accepted")
	}
	if _, err := coordinator.ExplainSelection(1, "gemma3:4b", "text"); err == nil {
		t.Fatal("missing service accepted")
	}
	if _, err := coordinator.DraftFlashcards(1, "gemma3:4b", "text"); err == nil {
		t.Fatal("missing service accepted")
	}
}
