package export

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"logbook/internal/notes"
	"logbook/internal/testing/dbtest"
)

func TestExportPDFWritesReadableArtifact(t *testing.T) {
	fixture := dbtest.NewWorkspace(t)
	notesSvc := notes.NewService(staticWorkspaceProvider{workspace: fixture.Workspace})
	exportSvc := NewService(notesSvc, staticWorkspaceProvider{workspace: fixture.Workspace})
	created, err := notesSvc.Create("Mitochondria", "# Title\n\nATP powers the cell.")
	if err != nil {
		t.Fatalf("Create() error = %v", err)
	}
	dest := filepath.Join(t.TempDir(), "note.pdf")
	if err := exportSvc.ExportPDF(created.ID, dest); err != nil {
		t.Fatalf("ExportPDF() error = %v", err)
	}
	raw, err := os.ReadFile(dest)
	if err != nil {
		t.Fatalf("ReadFile() error = %v", err)
	}
	if !strings.HasPrefix(string(raw), "%PDF-") {
		t.Fatalf("not a pdf: %q", raw[:20])
	}
	if !strings.Contains(string(raw), "Mitochondria") {
		t.Fatal("pdf missing title text")
	}
	// Markdown unchanged
	note, err := notesSvc.Get(created.ID)
	if err != nil {
		t.Fatalf("Get() error = %v", err)
	}
	if note.BodyMarkdown != "# Title\n\nATP powers the cell." {
		t.Fatalf("markdown mutated: %q", note.BodyMarkdown)
	}
}
