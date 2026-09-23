package export

import (
	"fmt"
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
	exportSvc := NewService(notesSvc, staticWorkspaceProvider{workspace: fixture.Workspace}, nil)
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

func TestMinimalPDFPaginatesLongNotes(t *testing.T) {
	lines := make([]string, 60)
	for i := range lines {
		lines[i] = fmt.Sprintf("line-%02d", i+1)
	}

	raw := string(minimalPDF("Long note", strings.Join(lines, "\n")))

	if !strings.Contains(raw, "/Count 2") {
		t.Fatalf("page tree does not contain two pages")
	}
	if !strings.Contains(raw, "line-60") {
		t.Fatal("last line is missing from PDF content")
	}
}
