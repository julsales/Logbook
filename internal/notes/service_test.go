package notes

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"logbook/internal/testing/dbtest"
	"logbook/internal/workspace"
)

type staticWorkspaceProvider struct {
	workspace *workspace.Workspace
}

func (p staticWorkspaceProvider) Current() (*workspace.Workspace, error) {
	return p.workspace, nil
}

func TestCreateNoteWritesMarkdownFileAndPersistsMetadata(t *testing.T) {
	fixture := dbtest.NewWorkspace(t)
	service := NewService(staticWorkspaceProvider{workspace: fixture.Workspace})

	created, err := service.Create("Cell Respiration", "ATP comes from oxidative phosphorylation.")
	if err != nil {
		t.Fatalf("Create() error = %v", err)
	}
	if created.ID == 0 {
		t.Fatal("Create() returned zero ID")
	}
	if created.Source != "manual" {
		t.Fatalf("created.Source = %q, want %q", created.Source, "manual")
	}

	stored, err := service.Get(created.ID)
	if err != nil {
		t.Fatalf("Get() error = %v", err)
	}
	if stored.Title != "Cell Respiration" {
		t.Fatalf("stored.Title = %q, want %q", stored.Title, "Cell Respiration")
	}
	if stored.BodyMarkdown != "ATP comes from oxidative phosphorylation." {
		t.Fatalf("stored.BodyMarkdown = %q, want %q", stored.BodyMarkdown, "ATP comes from oxidative phosphorylation.")
	}
	if stored.SourcePath == "" {
		t.Fatal("stored.SourcePath = empty, want markdown file path")
	}

	markdownPath := filepath.Join(fixture.FilesDir, stored.SourcePath)
	content, err := os.ReadFile(markdownPath)
	if err != nil {
		t.Fatalf("ReadFile(%q) error = %v", markdownPath, err)
	}
	if string(content) != "ATP comes from oxidative phosphorylation." {
		t.Fatalf("markdown file content = %q, want %q", string(content), "ATP comes from oxidative phosphorylation.")
	}
}

func TestUpdateNoteRewritesMarkdownFile(t *testing.T) {
	fixture := dbtest.NewWorkspace(t)
	service := NewService(staticWorkspaceProvider{workspace: fixture.Workspace})

	created, err := service.Create("Cell Respiration", "ATP")
	if err != nil {
		t.Fatalf("Create() error = %v", err)
	}

	time.Sleep(10 * time.Millisecond)
	updated, err := service.Update(created.ID, "Cell Respiration", "ATP and NADH")
	if err != nil {
		t.Fatalf("Update() error = %v", err)
	}
	if updated.BodyMarkdown != "ATP and NADH" {
		t.Fatalf("updated.BodyMarkdown = %q, want %q", updated.BodyMarkdown, "ATP and NADH")
	}
	if updated.UpdatedAt == created.UpdatedAt {
		t.Fatalf("updated.UpdatedAt = %q, want it to change from %q", updated.UpdatedAt, created.UpdatedAt)
	}

	content, err := os.ReadFile(filepath.Join(fixture.FilesDir, updated.SourcePath))
	if err != nil {
		t.Fatalf("ReadFile() error = %v", err)
	}
	if string(content) != "ATP and NADH" {
		t.Fatalf("markdown file content = %q, want %q", string(content), "ATP and NADH")
	}
}

func TestDeleteNoteRemovesFileAndRow(t *testing.T) {
	fixture := dbtest.NewWorkspace(t)
	service := NewService(staticWorkspaceProvider{workspace: fixture.Workspace})

	created, err := service.Create("Cell Respiration", "ATP")
	if err != nil {
		t.Fatalf("Create() error = %v", err)
	}

	if err := service.Delete(created.ID); err != nil {
		t.Fatalf("Delete() error = %v", err)
	}

	if _, err := service.Get(created.ID); err == nil {
		t.Fatal("Get() error = nil after Delete(), want failure")
	}
	if _, err := os.Stat(filepath.Join(fixture.FilesDir, created.SourcePath)); !os.IsNotExist(err) {
		t.Fatalf("markdown file still exists after delete: err=%v", err)
	}
}

func TestListNotesReturnsSummariesSortedByUpdatedAt(t *testing.T) {
	fixture := dbtest.NewWorkspace(t)
	service := NewService(staticWorkspaceProvider{workspace: fixture.Workspace})

	first, err := service.Create("Alpha", "first body")
	if err != nil {
		t.Fatalf("Create() first error = %v", err)
	}
	time.Sleep(10 * time.Millisecond)
	second, err := service.Create("Beta", "second body with more text")
	if err != nil {
		t.Fatalf("Create() second error = %v", err)
	}

	summaries, err := service.List()
	if err != nil {
		t.Fatalf("List() error = %v", err)
	}
	if len(summaries) != 2 {
		t.Fatalf("len(summaries) = %d, want %d", len(summaries), 2)
	}
	if summaries[0].ID != second.ID {
		t.Fatalf("summaries[0].ID = %d, want %d", summaries[0].ID, second.ID)
	}
	if summaries[1].ID != first.ID {
		t.Fatalf("summaries[1].ID = %d, want %d", summaries[1].ID, first.ID)
	}
	if summaries[0].Preview == "" {
		t.Fatal("summaries[0].Preview = empty, want preview text")
	}
}

func TestReconcileNoteDetectsExternalEdit(t *testing.T) {
	fixture := dbtest.NewWorkspace(t)
	service := NewService(staticWorkspaceProvider{workspace: fixture.Workspace})

	created, err := service.Create("Cell Respiration", "original body")
	if err != nil {
		t.Fatalf("Create() error = %v", err)
	}

	if err := os.WriteFile(filepath.Join(fixture.FilesDir, created.SourcePath), []byte("edited outside"), 0o600); err != nil {
		t.Fatalf("WriteFile() error = %v", err)
	}

	reconciled, err := service.ReconcileNote(created.ID)
	if err != nil {
		t.Fatalf("ReconcileNote() error = %v", err)
	}
	if reconciled.BodyMarkdown != "edited outside" {
		t.Fatalf("reconciled.BodyMarkdown = %q, want %q", reconciled.BodyMarkdown, "edited outside")
	}

	stored, err := service.Get(created.ID)
	if err != nil {
		t.Fatalf("Get() error = %v", err)
	}
	if stored.BodyMarkdown != "edited outside" {
		t.Fatalf("Get() body after reconcile = %q, want %q", stored.BodyMarkdown, "edited outside")
	}
}

func TestReconcileNoteDetectsMissingFile(t *testing.T) {
	fixture := dbtest.NewWorkspace(t)
	service := NewService(staticWorkspaceProvider{workspace: fixture.Workspace})

	created, err := service.Create("Cell Respiration", "some body")
	if err != nil {
		t.Fatalf("Create() error = %v", err)
	}

	if err := os.Remove(filepath.Join(fixture.FilesDir, created.SourcePath)); err != nil {
		t.Fatalf("Remove() error = %v", err)
	}

	status, err := service.CheckFileStatus(created.ID)
	if err != nil {
		t.Fatalf("CheckFileStatus() error = %v", err)
	}
	if status != FileMissing {
		t.Fatalf("status = %q, want %q", status, FileMissing)
	}
}

func TestReconcileAllNotesSkipsNotesWithoutSourcePath(t *testing.T) {
	fixture := dbtest.NewWorkspace(t)
	service := NewService(staticWorkspaceProvider{workspace: fixture.Workspace})

	withPath, err := service.Create("Has File", "body")
	if err != nil {
		t.Fatalf("Create() error = %v", err)
	}

	if err := os.WriteFile(filepath.Join(fixture.FilesDir, withPath.SourcePath), []byte("changed outside"), 0o600); err != nil {
		t.Fatalf("WriteFile() error = %v", err)
	}

	result, err := service.ReconcileAll()
	if err != nil {
		t.Fatalf("ReconcileAll() error = %v", err)
	}
	if result.Reconciled < 1 {
		t.Fatalf("count = %d, want >= 1", result.Reconciled)
	}
	if result.Missing != 0 {
		t.Fatalf("missing = %d, want 0", result.Missing)
	}

	stored, err := service.Get(withPath.ID)
	if err != nil {
		t.Fatalf("Get() error = %v", err)
	}
	if stored.BodyMarkdown != "changed outside" {
		t.Fatalf("stored.BodyMarkdown = %q, want %q", stored.BodyMarkdown, "changed outside")
	}
}

func TestGetReconcilesFromAuthoritativeMarkdownFile(t *testing.T) {
	fixture := dbtest.NewWorkspace(t)
	service := NewService(staticWorkspaceProvider{workspace: fixture.Workspace})

	created, err := service.Create("ATP Notes", "SQLite body")
	if err != nil {
		t.Fatalf("Create() error = %v", err)
	}

	if err := os.WriteFile(filepath.Join(fixture.FilesDir, created.SourcePath), []byte("authoritative file body"), 0o600); err != nil {
		t.Fatalf("WriteFile() error = %v", err)
	}

	stored, err := service.Get(created.ID)
	if err != nil {
		t.Fatalf("Get() error = %v", err)
	}
	if stored.BodyMarkdown != "authoritative file body" {
		t.Fatalf("Get() body = %q, want %q (Markdown file should be authoritative)", stored.BodyMarkdown, "authoritative file body")
	}
}

func TestUpdateNoteWritesFileBeforeSQLite(t *testing.T) {
	fixture := dbtest.NewWorkspace(t)
	service := NewService(staticWorkspaceProvider{workspace: fixture.Workspace})

	created, err := service.Create("Ordering", "before")
	if err != nil {
		t.Fatalf("Create() error = %v", err)
	}

	if _, err := service.Update(created.ID, "Ordering", "after"); err != nil {
		t.Fatalf("Update() error = %v", err)
	}

	fileBody, err := os.ReadFile(filepath.Join(fixture.FilesDir, created.SourcePath))
	if err != nil {
		t.Fatalf("ReadFile() error = %v", err)
	}

	stored, err := service.Get(created.ID)
	if err != nil {
		t.Fatalf("Get() error = %v", err)
	}

	if string(fileBody) != "after" {
		t.Fatalf("file body = %q, want %q", string(fileBody), "after")
	}
	if stored.BodyMarkdown != "after" {
		t.Fatalf("stored.BodyMarkdown = %q, want %q", stored.BodyMarkdown, "after")
	}
}

func TestValidateVaultPathRejectsTraversal(t *testing.T) {
	filesDir := t.TempDir()

	tests := []struct {
		name         string
		relativePath string
		wantErr      bool
	}{
		{"clean relative", "notes/biology.md", false},
		{"dot-dot escape", "../outside.md", true},
		{"absolute path", "/etc/passwd", true},
		{"simple name", "42-mitochondria.md", false},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			_, err := validateVaultPath(filesDir, tt.relativePath)
			if (err != nil) != tt.wantErr {
				t.Errorf("validateVaultPath(%q, %q) error = %v, wantErr = %v", filesDir, tt.relativePath, err, tt.wantErr)
			}
		})
	}
}

func TestValidateVaultPathRejectsPathOutsideVault(t *testing.T) {
	filesDir := t.TempDir()
	otherDir := t.TempDir()

	if err := os.WriteFile(filepath.Join(otherDir, "escape.md"), []byte("bad"), 0o600); err != nil {
		t.Fatalf("WriteFile() error = %v", err)
	}

	_, err := validateVaultPath(filesDir, filepath.Join("..", filepath.Base(otherDir), "escape.md"))
	if err == nil {
		t.Fatal("vault path check allowed traversal outside filesDir")
	}
}

func TestValidateVaultPathRejectsSymlinkEscape(t *testing.T) {
	filesDir := t.TempDir()
	outsideDir := t.TempDir()
	outside := filepath.Join(outsideDir, "outside.md")
	if err := os.WriteFile(outside, []byte("outside"), 0o600); err != nil {
		t.Fatalf("WriteFile() error = %v", err)
	}

	subdir := filepath.Join(filesDir, "subdir")
	if err := os.MkdirAll(subdir, 0o700); err != nil {
		t.Fatalf("MkdirAll() error = %v", err)
	}
	symlink := filepath.Join(subdir, "escape-link.md")
	if err := os.Symlink(outside, symlink); err != nil {
		t.Skipf("symlink creation failed (may need privileges): %v", err)
	}

	_, err := validateVaultPath(filesDir, "subdir/escape-link.md")
	if err == nil {
		t.Fatal("vault path check allowed symlink pointing outside vault")
	}
	if !strings.Contains(err.Error(), "outside vault") && !strings.Contains(err.Error(), "escapes") {
		t.Fatalf("expected escape-related error, got: %v", err)
	}
}

func TestValidateVaultPathRejectsSymlinkWithMultipleMissingDescendants(t *testing.T) {
	filesDir := t.TempDir()
	outsideDir := t.TempDir()

	linkDir := filepath.Join(filesDir, "link")
	if err := os.Symlink(outsideDir, linkDir); err != nil {
		t.Skipf("symlink creation failed (may need privileges): %v", err)
	}

	_, err := validateVaultPath(filesDir, "link/a/b/c.md")
	if err == nil {
		t.Fatal("vault path check allowed symlink with multiple missing descendants")
	}
}

func TestValidateVaultPathRejectsSiblingPrefix(t *testing.T) {
	filesDir := t.TempDir()
	if err := os.MkdirAll(filepath.Join(filesDir, "subdir"), 0o700); err != nil {
		t.Fatalf("MkdirAll() error = %v", err)
	}

	sibling := filesDir + "-other"
	if err := os.MkdirAll(sibling, 0o700); err != nil {
		t.Fatalf("MkdirAll() error = %v", err)
	}
	if err := os.WriteFile(filepath.Join(sibling, "escape.md"), []byte("bad"), 0o600); err != nil {
		t.Fatalf("WriteFile() error = %v", err)
	}

	_, err := validateVaultPath(filesDir, filepath.Join("..", filepath.Base(sibling), "escape.md"))
	if err == nil {
		t.Fatal("vault path check allowed sibling-prefix path escape")
	}
}

func TestCreateImportedWithPathSkipsDuplicateSourcePath(t *testing.T) {
	fixture := dbtest.NewWorkspace(t)
	service := NewService(staticWorkspaceProvider{workspace: fixture.Workspace})

	first, err := service.CreateImportedWithPath("Cell Respiration", "first body", "obsidian", "Biology/cells.md")
	if err != nil {
		t.Fatalf("first CreateImportedWithPath() error = %v", err)
	}

	second, err := service.CreateImportedWithPath("Cell Respiration Copy", "second body", "obsidian", "Biology/cells.md")
	if err != nil {
		t.Fatalf("second CreateImportedWithPath() error = %v", err)
	}

	if second.ID != first.ID {
		t.Fatalf("duplicate import created new note ID = %d, want same as first ID = %d", second.ID, first.ID)
	}
	if second.BodyMarkdown != "first body" {
		t.Fatalf("duplicate import body = %q, want %q (should return existing note)", second.BodyMarkdown, "first body")
	}
}

func TestValidateVaultPathRejectsSymlinkParentDirectory(t *testing.T) {
	filesDir := t.TempDir()
	outsideDir := t.TempDir()

	symlinkDir := filepath.Join(filesDir, "linkdir")
	if err := os.Symlink(outsideDir, symlinkDir); err != nil {
		t.Skipf("symlink creation failed (may need privileges): %v", err)
	}

	_, err := validateVaultPath(filesDir, "linkdir/bad.md")
	if err == nil {
		t.Fatal("vault path check allowed symlink parent directory pointing outside vault for a new file")
	}
}

func TestValidateVaultPathResolvesThroughExistingSymlinkToOutside(t *testing.T) {
	filesDir := t.TempDir()
	outsideDir := t.TempDir()
	outsideFile := filepath.Join(outsideDir, "real.md")
	if err := os.WriteFile(outsideFile, []byte("data"), 0o600); err != nil {
		t.Fatalf("WriteFile() error = %v", err)
	}

	symlinkDir := filepath.Join(filesDir, "linkdir")
	if err := os.Symlink(outsideDir, symlinkDir); err != nil {
		t.Skipf("symlink creation failed (may need privileges): %v", err)
	}

	_, err := validateVaultPath(filesDir, "linkdir/real.md")
	if err == nil {
		t.Fatal("vault path check allowed existing file through symlink parent directory pointing outside vault")
	}
}
