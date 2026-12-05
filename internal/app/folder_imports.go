package app

import (
	"context"
	"errors"
	"fmt"
	"path/filepath"
	"sync"

	"logbook/internal/ingest"
)

type folderImporter interface {
	ImportDirectoryAs(ctx context.Context, sourceDir string, mode ingest.DirectoryMode, emit func(ingest.Progress)) (ingest.DirectoryResult, error)
}

type FolderImportStatus string

const (
	FolderImportDone    FolderImportStatus = "done"
	FolderImportStopped FolderImportStatus = "stopped"
	FolderImportFailed  FolderImportStatus = "failed"
)

// FolderImportOutcome is what a finished folder import shows: how it ended
// and what it brought in. Name is the imported folder's name.
type FolderImportOutcome struct {
	Status       FolderImportStatus   `json:"status"`
	Name         string               `json:"name"`
	Imported     int                  `json:"imported"`
	Total        int                  `json:"total"`
	Notebooks    []string             `json:"notebooks"`
	LooseNotes   int                  `json:"looseNotes"`
	Skipped      []ingest.SkippedFile `json:"skipped"`
	SkippedCount int                  `json:"skippedCount"`
}

// FolderImports runs folder imports as cancellable background jobs and keeps
// each job's outcome until the next import starts, so the interface can show
// the result of an import that ended while its dialog was closed.
type FolderImports struct {
	ops      *Operations
	importer folderImporter
	mu       sync.Mutex
	outcomes map[string]FolderImportOutcome
}

func NewFolderImports(ops *Operations, importer folderImporter) *FolderImports {
	return &FolderImports{ops: ops, importer: importer, outcomes: map[string]FolderImportOutcome{}}
}

// Start begins importing sourceDir and returns the job to follow through the
// operation events. Progress carries the count; the outcome is read with
// Result once the job's terminal event arrives.
func (f *FolderImports) Start(sourceDir string, mode string) (string, error) {
	if f == nil || f.ops == nil || f.importer == nil {
		return "", errors.New("import is not ready")
	}
	directoryMode := ingest.DirectoryMode(mode)
	if directoryMode != ingest.OneNotebook && directoryMode != ingest.NotebookPerFolder {
		return "", fmt.Errorf("unknown folder import mode %q", mode)
	}
	name := filepath.Base(filepath.Clean(sourceDir))
	jobID := make(chan string, 1)
	id, err := f.ops.Start("import", "folder", func(ctx context.Context, emit func(int, int, string)) (string, error) {
		result, importErr := f.importer.ImportDirectoryAs(ctx, sourceDir, directoryMode, func(progress ingest.Progress) {
			emit(progress.Current, progress.Total, filepath.Base(progress.CurrentFile))
		})
		outcome := FolderImportOutcome{
			Status: FolderImportDone, Name: name,
			Imported: result.Imported, Total: result.Total, Notebooks: result.Notebooks,
			LooseNotes: result.LooseNotes, Skipped: result.Skipped, SkippedCount: result.SkippedCount,
		}
		switch {
		case ctx.Err() != nil:
			outcome.Status = FolderImportStopped
		case importErr != nil:
			outcome.Status = FolderImportFailed
		}
		f.store(<-jobID, outcome)
		if importErr != nil && ctx.Err() == nil {
			// The cause may name folders on the user's disk, so it stays out
			// of the event and of the logs.
			return "", errors.New("folder import failed")
		}
		return fmt.Sprintf("imported %d notes", result.Imported), nil
	})
	if err != nil {
		return "", err
	}
	f.mu.Lock()
	f.outcomes = map[string]FolderImportOutcome{}
	f.mu.Unlock()
	jobID <- id
	return id, nil
}

func (f *FolderImports) store(jobID string, outcome FolderImportOutcome) {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.outcomes[jobID] = outcome
}

// Result returns the outcome of a finished job.
func (f *FolderImports) Result(jobID string) (FolderImportOutcome, error) {
	if f == nil {
		return FolderImportOutcome{}, errors.New("import is not ready")
	}
	f.mu.Lock()
	defer f.mu.Unlock()
	outcome, ok := f.outcomes[jobID]
	if !ok {
		return FolderImportOutcome{}, errors.New("no finished import with this id")
	}
	return outcome, nil
}
