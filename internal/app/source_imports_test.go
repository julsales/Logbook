package app

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"logbook/internal/sourcedocs"
)

type fakeSourceImporter struct {
	run func(context.Context, sourcedocs.ApprovedPDF) (sourcedocs.Document, error)
}

func (f fakeSourceImporter) ImportApproved(ctx context.Context, source sourcedocs.ApprovedPDF) (sourcedocs.Document, error) {
	return f.run(ctx, source)
}
func (f fakeSourceImporter) Text(context.Context, int64) (string, error) { return "cached", nil }

func TestSourceImportsWorkflow(t *testing.T) {
	for _, outcome := range []string{"success", "picker cancel", "picker error", "workspace error", "import error", "cancel job"} {
		t.Run(outcome, func(t *testing.T) {
			path := filepath.Join(t.TempDir(), "reference.pdf")
			if err := os.WriteFile(path, []byte("%PDF-1.4 approved"), 0600); err != nil {
				t.Fatal(err)
			}
			events := make(chan OperationEvent, 4)
			ops := NewOperations(func(_ string, event OperationEvent) { events <- event })
			defer ops.CancelAllAndWait()
			started := make(chan struct{})
			importer := fakeSourceImporter{run: func(ctx context.Context, _ sourcedocs.ApprovedPDF) (sourcedocs.Document, error) {
				close(started)
				if outcome == "cancel job" {
					<-ctx.Done()
					return sourcedocs.Document{}, ctx.Err()
				}
				if outcome == "import error" {
					return sourcedocs.Document{}, errors.New("PRIVATE PDF text and source path")
				}
				return sourcedocs.Document{ID: 1, Title: "PRIVATE title"}, nil
			}}
			ensured, picked := false, false
			coordinator := NewSourceImports(ops, importer, func() error {
				ensured = true
				if outcome == "workspace error" {
					return errors.New("workspace failed")
				}
				ops.SetWorkspace("workspace")
				return nil
			}, func(context.Context) (string, error) {
				if !ensured {
					t.Error("picker opened before workspace setup")
				}
				picked = true
				if outcome == "picker cancel" {
					return "", nil
				}
				if outcome == "picker error" {
					return "", errors.New("picker failed")
				}
				return path, nil
			})
			id, err := coordinator.Start(context.Background())
			if outcome == "workspace error" || outcome == "picker error" {
				if err == nil || id != "" {
					t.Fatal("setup failure started a job")
				}
				if outcome == "workspace error" && picked {
					t.Fatal("picker opened despite workspace failure")
				}
				return
			}
			if err != nil {
				t.Fatal(err)
			}
			if outcome == "picker cancel" {
				if id != "" {
					t.Fatal("canceled picker started job")
				}
				select {
				case <-started:
					t.Fatal("import ran")
				default:
				}
				return
			}
			if id == "" {
				t.Fatal("no job id")
			}
			select {
			case <-started:
			case <-time.After(time.Second):
				t.Fatal("job did not start")
			}
			if outcome == "cancel job" {
				ops.CancelAllAndWait()
			}
			var terminal OperationEvent
			progress := 0
			for !terminal.Terminal {
				select {
				case event := <-events:
					if strings.Contains(event.Message, "PRIVATE") || strings.Contains(event.DisplayLabel, "PRIVATE") {
						t.Fatal("event leaked private text")
					}
					if event.Terminal {
						terminal = event
					} else if event.Current == 1 && event.Total == 1 {
						progress++
					}
				case <-time.After(time.Second):
					t.Fatal("no terminal event")
				}
			}
			want := StatusSuccess
			if outcome == "import error" {
				want = StatusError
			}
			if outcome == "cancel job" {
				want = StatusCanceled
			}
			if terminal.Status != want || terminal.Format != "kb-pdf" || terminal.JobID != id {
				t.Fatalf("terminal = %+v", terminal)
			}
			if outcome == "success" && progress != 1 {
				t.Fatal("missing progress")
			}
		})
	}
}

func TestSourceImportsRequiresApproval(t *testing.T) {
	calls := 0
	ops := NewOperations(nil)
	ops.SetWorkspace("workspace")
	importer := fakeSourceImporter{run: func(context.Context, sourcedocs.ApprovedPDF) (sourcedocs.Document, error) {
		calls++
		return sourcedocs.Document{}, nil
	}}
	coordinator := NewSourceImports(ops, importer, nil, nil)
	if _, err := coordinator.Import(filepath.Join(t.TempDir(), "unpicked.pdf")); err == nil {
		t.Fatal("unpicked file accepted")
	}
	if _, err := coordinator.Start(nil); err == nil {
		t.Fatal("missing app context accepted")
	}
	if calls != 0 {
		t.Fatal("unapproved import called service")
	}
}
