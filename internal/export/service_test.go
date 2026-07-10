package export

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"logbook/internal/notes"
	"logbook/internal/testing/dbtest"
	"logbook/internal/workspace"
)

type staticWorkspaceProvider struct {
	workspace *workspace.Workspace
}

func (p staticWorkspaceProvider) Current() (*workspace.Workspace, error) {
	return p.workspace, nil
}

func TestExportMarkdownWritesFileAndRecordsExport(t *testing.T) {
	fixture := dbtest.NewWorkspace(t)
	notesSvc := notes.NewService(staticWorkspaceProvider{workspace: fixture.Workspace})
	exportSvc := NewService(notesSvc, staticWorkspaceProvider{workspace: fixture.Workspace})

	created, err := notesSvc.Create("Mitochondria", "# Mitochondria\n\nATP powers the cell.")
	if err != nil {
		t.Fatalf("Create() error = %v", err)
	}

	dest := filepath.Join(t.TempDir(), "mitochondria.md")
	if err := exportSvc.ExportMarkdown(created.ID, dest); err != nil {
		t.Fatalf("ExportMarkdown() error = %v", err)
	}

	content, err := os.ReadFile(dest)
	if err != nil {
		t.Fatalf("ReadFile() error = %v", err)
	}
	if string(content) != "# Mitochondria\n\nATP powers the cell." {
		t.Fatalf("exported content = %q, want %q", string(content), "# Mitochondria\n\nATP powers the cell.")
	}

	var kind, destPath string
	if err := fixture.DB().QueryRow(`SELECT kind, destination_path FROM exports ORDER BY id DESC LIMIT 1`).Scan(&kind, &destPath); err != nil {
		t.Fatalf("exports query error = %v", err)
	}
	if kind != "markdown" {
		t.Fatalf("kind = %q, want %q", kind, "markdown")
	}
	if destPath != dest {
		t.Fatalf("destPath = %q, want %q", destPath, dest)
	}
}

func TestExportTxtWritesPlainText(t *testing.T) {
	fixture := dbtest.NewWorkspace(t)
	notesSvc := notes.NewService(staticWorkspaceProvider{workspace: fixture.Workspace})
	exportSvc := NewService(notesSvc, staticWorkspaceProvider{workspace: fixture.Workspace})

	created, err := notesSvc.Create("Mitochondria", "# Mitochondria\n\nATP powers the cell.")
	if err != nil {
		t.Fatalf("Create() error = %v", err)
	}

	dest := filepath.Join(t.TempDir(), "mitochondria.txt")
	if err := exportSvc.ExportTxt(created.ID, dest); err != nil {
		t.Fatalf("ExportTxt() error = %v", err)
	}

	content, err := os.ReadFile(dest)
	if err != nil {
		t.Fatalf("ReadFile() error = %v", err)
	}
	if string(content) != "# Mitochondria\n\nATP powers the cell." {
		t.Fatalf("exported content = %q", string(content))
	}
}

func TestExportJSONWritesStructuredNote(t *testing.T) {
	fixture := dbtest.NewWorkspace(t)
	notesSvc := notes.NewService(staticWorkspaceProvider{workspace: fixture.Workspace})
	exportSvc := NewService(notesSvc, staticWorkspaceProvider{workspace: fixture.Workspace})

	created, err := notesSvc.Create("Mitochondria", "ATP powers the cell.")
	if err != nil {
		t.Fatalf("Create() error = %v", err)
	}

	dest := filepath.Join(t.TempDir(), "mitochondria.json")
	if err := exportSvc.ExportJSON(created.ID, dest); err != nil {
		t.Fatalf("ExportJSON() error = %v", err)
	}

	raw, err := os.ReadFile(dest)
	if err != nil {
		t.Fatalf("ReadFile() error = %v", err)
	}

	var exported NoteForExport
	if err := json.Unmarshal(raw, &exported); err != nil {
		t.Fatalf("json.Unmarshal error = %v", err)
	}
	if exported.Title != "Mitochondria" {
		t.Fatalf("exported.Title = %q, want %q", exported.Title, "Mitochondria")
	}
	if exported.BodyMarkdown != "ATP powers the cell." {
		t.Fatalf("exported.BodyMarkdown = %q", exported.BodyMarkdown)
	}
}

func TestExportAnkiTSVWritesTabSeparatedCards(t *testing.T) {
	fixture := dbtest.NewWorkspace(t)
	notesSvc := notes.NewService(staticWorkspaceProvider{workspace: fixture.Workspace})
	exportSvc := NewService(notesSvc, staticWorkspaceProvider{workspace: fixture.Workspace})

	created, err := notesSvc.Create("Mitochondria", "# Title\n\nBody paragraph.")
	if err != nil {
		t.Fatalf("Create() error = %v", err)
	}

	dest := filepath.Join(t.TempDir(), "mitochondria-anki.txt")
	if err := exportSvc.ExportAnkiTSV(created.ID, dest); err != nil {
		t.Fatalf("ExportAnkiTSV() error = %v", err)
	}

	content, err := os.ReadFile(dest)
	if err != nil {
		t.Fatalf("ReadFile() error = %v", err)
	}
	trimmed := strings.TrimSpace(string(content))
	lines := strings.Split(trimmed, "\n")
	if len(lines) < 3 {
		t.Fatalf("len(lines) = %d, want >= 3 (header + at least 2 cards)", len(lines))
	}
	if lines[0] != "Front\tBack" {
		t.Fatalf("header = %q, want %q", lines[0], "Front\tBack")
	}
	hasTabs := 0
	for _, line := range lines[1:] {
		if strings.Contains(line, "\t") {
			hasTabs++
		}
	}
	if hasTabs < 2 {
		t.Fatalf("card lines with tabs = %d, want >= 2", hasTabs)
	}
}

func TestValidateExportPathRejectsEmpty(t *testing.T) {
	if _, err := validateExportPath(""); err == nil {
		t.Fatal("validateExportPath(\"\") error = nil, want rejection")
	}
}

func TestValidateExportPathRejectsTraversal(t *testing.T) {
	paths := []string{"../outside.md", "a/../../outside.md", "a/../b/../../outside.md"}
	for _, p := range paths {
		if _, err := validateExportPath(p); err == nil {
			t.Fatalf("validateExportPath(%q) error = nil, want traversal rejection", p)
		}
	}
}

func TestValidateExportPathAcceptsCleanRelativePath(t *testing.T) {
	clean, err := validateExportPath("export.md")
	if err != nil {
		t.Fatalf("validateExportPath(\"export.md\") error = %v", err)
	}
	if clean == "" {
		t.Fatal("validateExportPath(\"export.md\") returned empty path")
	}
}

func TestValidateExportPathRejectsParentSymlinkEscape(t *testing.T) {
	realDir := filepath.Join(t.TempDir(), "real")
	if err := os.MkdirAll(realDir, 0o700); err != nil {
		t.Fatalf("MkdirAll() error = %v", err)
	}

	symlinkDir := filepath.Join(t.TempDir(), "link")
	if err := os.Symlink(realDir, symlinkDir); err != nil {
		t.Skip("symlink not supported on this platform")
	}

	dest := filepath.Join(symlinkDir, "out.md")
	safe, err := validateExportPath(dest)
	if err != nil {
		t.Fatalf("validateExportPath() error = %v", err)
	}
	want := filepath.Join(realDir, "out.md")
	if safe != want {
		t.Fatalf("safe = %q, want resolved symlink parent %q", safe, want)
	}
}