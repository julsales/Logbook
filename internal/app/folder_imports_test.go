package app

import (
	"context"
	"errors"
	"testing"
	"time"

	"logbook/internal/ingest"
)

type fakeFolderImporter struct {
	run func(ctx context.Context, emit func(ingest.Progress)) (ingest.DirectoryResult, error)
}

func (f fakeFolderImporter) ImportDirectoryAs(ctx context.Context, _ string, _ ingest.DirectoryMode, emit func(ingest.Progress)) (ingest.DirectoryResult, error) {
	return f.run(ctx, emit)
}

func startFolderImport(t *testing.T, importer fakeFolderImporter) (*FolderImports, string, chan OperationEvent, *Operations) {
	t.Helper()
	terminal := make(chan OperationEvent, 1)
	ops := NewOperations(func(_ string, payload OperationEvent) {
		if payload.Terminal {
			terminal <- payload
		}
	})
	ops.SetWorkspace("ws-1")
	imports := NewFolderImports(ops, importer)
	jobID, err := imports.Start("/vault/University", "single")
	if err != nil {
		t.Fatalf("Start() error = %v", err)
	}
	return imports, jobID, terminal, ops
}

func waitTerminal(t *testing.T, terminal chan OperationEvent) OperationEvent {
	t.Helper()
	select {
	case event := <-terminal:
		return event
	case <-time.After(2 * time.Second):
		t.Fatal("timeout waiting for the import to end")
		return OperationEvent{}
	}
}

func TestFolderImportsKeepsTheResultForTheInterface(t *testing.T) {
	imports, jobID, terminal, _ := startFolderImport(t, fakeFolderImporter{run: func(_ context.Context, emit func(ingest.Progress)) (ingest.DirectoryResult, error) {
		emit(ingest.Progress{Current: 1, Total: 1, CurrentFile: "a.md"})
		return ingest.DirectoryResult{Imported: 1, Total: 1, Notebooks: []string{"University"}}, nil
	}})

	if event := waitTerminal(t, terminal); event.Status != StatusSuccess {
		t.Fatalf("status = %q, want success", event.Status)
	}
	outcome, err := imports.Result(jobID)
	if err != nil {
		t.Fatalf("Result() error = %v", err)
	}
	if outcome.Status != FolderImportDone || outcome.Imported != 1 || outcome.Name != "University" || len(outcome.Notebooks) != 1 {
		t.Fatalf("outcome = %+v", outcome)
	}
	if _, err := imports.Result("other-job"); err == nil {
		t.Fatal("Result(unknown job) error = nil")
	}
}

func TestFolderImportsReportsAStoppedImportWithWhatItKept(t *testing.T) {
	started := make(chan struct{})
	imports, jobID, terminal, ops := startFolderImport(t, fakeFolderImporter{run: func(ctx context.Context, _ func(ingest.Progress)) (ingest.DirectoryResult, error) {
		close(started)
		<-ctx.Done()
		return ingest.DirectoryResult{Imported: 2, Total: 5}, ctx.Err()
	}})
	<-started
	ops.Cancel(jobID)

	if event := waitTerminal(t, terminal); event.Status != StatusCanceled {
		t.Fatalf("status = %q, want canceled", event.Status)
	}
	outcome, err := imports.Result(jobID)
	if err != nil {
		t.Fatalf("Result() error = %v", err)
	}
	if outcome.Status != FolderImportStopped || outcome.Imported != 2 || outcome.Total != 5 {
		t.Fatalf("outcome = %+v", outcome)
	}
}

func TestFolderImportsReportsAFailureWithoutLeakingThePath(t *testing.T) {
	imports, jobID, terminal, _ := startFolderImport(t, fakeFolderImporter{run: func(context.Context, func(ingest.Progress)) (ingest.DirectoryResult, error) {
		return ingest.DirectoryResult{}, errors.New("open /home/someone/vault: permission denied")
	}})

	if event := waitTerminal(t, terminal); event.Status != StatusError {
		t.Fatalf("status = %q, want error", event.Status)
	}
	outcome, _ := imports.Result(jobID)
	if outcome.Status != FolderImportFailed || outcome.Imported != 0 {
		t.Fatalf("outcome = %+v", outcome)
	}
}

func TestFolderImportsRejectsAnUnknownMode(t *testing.T) {
	ops := NewOperations(nil)
	ops.SetWorkspace("ws-1")
	imports := NewFolderImports(ops, fakeFolderImporter{})
	if _, err := imports.Start("/vault", "sideways"); err == nil {
		t.Fatal("Start(unknown mode) error = nil")
	}
}
