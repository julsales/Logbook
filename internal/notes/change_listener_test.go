package notes

import (
	"os"
	"path/filepath"
	"testing"

	"logbook/internal/testing/dbtest"
)

func newListenedService(t *testing.T) (*Service, *dbtest.WorkspaceFixture, *int) {
	t.Helper()
	fixture := dbtest.NewWorkspace(t)
	service := NewService(staticWorkspaceProvider{workspace: fixture.Workspace})
	calls := 0
	service.SetOnChange(func() { calls++ })
	return service, fixture, &calls
}

func TestOnChangeFiresWhenNoteIsCreated(t *testing.T) {
	service, _, calls := newListenedService(t)
	if _, err := service.Create("Cells", "Mitochondria produce ATP."); err != nil {
		t.Fatalf("Create() error = %v", err)
	}
	if *calls != 1 {
		t.Fatalf("onChange calls = %d, want 1", *calls)
	}
}

func TestOnChangeFiresWhenNoteIsImportedWithPath(t *testing.T) {
	service, _, calls := newListenedService(t)
	if _, err := service.CreateImportedWithPath("Imported", "Body.", "import", "imported.md"); err != nil {
		t.Fatalf("CreateImportedWithPath() error = %v", err)
	}
	if *calls != 1 {
		t.Fatalf("onChange calls = %d, want 1", *calls)
	}
}

func TestOnChangeFiresWhenNoteIsSaved(t *testing.T) {
	service, _, calls := newListenedService(t)
	created, err := service.Create("Cells", "Old.")
	if err != nil {
		t.Fatalf("Create() error = %v", err)
	}
	*calls = 0
	if _, err := service.UpdateWithHash(SaveRequest{ID: created.ID, Title: "Cells", BodyMarkdown: "New.", ExpectedContentHash: created.ContentHash}); err != nil {
		t.Fatalf("UpdateWithHash() error = %v", err)
	}
	if *calls != 1 {
		t.Fatalf("onChange calls = %d, want 1", *calls)
	}
}

func TestOnChangeFiresWhenNoteIsDeleted(t *testing.T) {
	service, _, calls := newListenedService(t)
	created, err := service.Create("Cells", "Body.")
	if err != nil {
		t.Fatalf("Create() error = %v", err)
	}
	*calls = 0
	if err := service.Delete(created.ID); err != nil {
		t.Fatalf("Delete() error = %v", err)
	}
	if *calls != 1 {
		t.Fatalf("onChange calls = %d, want 1", *calls)
	}
}

func TestOnChangeFiresWhenExternalEditIsReconciled(t *testing.T) {
	service, fixture, calls := newListenedService(t)
	created, err := service.Create("Cells", "Old.")
	if err != nil {
		t.Fatalf("Create() error = %v", err)
	}
	*calls = 0
	if err := os.WriteFile(filepath.Join(fixture.FilesDir, created.SourcePath), []byte("edited outside"), 0o600); err != nil {
		t.Fatalf("write external edit: %v", err)
	}
	if _, err := service.ReconcileAll(); err != nil {
		t.Fatalf("ReconcileAll() error = %v", err)
	}
	if *calls != 1 {
		t.Fatalf("onChange calls = %d, want 1", *calls)
	}
}

func TestOnChangeStaysQuietWhenNothingChanged(t *testing.T) {
	service, _, calls := newListenedService(t)
	if _, err := service.Create("Cells", "Body."); err != nil {
		t.Fatalf("Create() error = %v", err)
	}
	*calls = 0
	if _, err := service.ReconcileAll(); err != nil {
		t.Fatalf("ReconcileAll() error = %v", err)
	}
	if *calls != 0 {
		t.Fatalf("onChange calls = %d after a no-op reconcile, want 0", *calls)
	}
}
