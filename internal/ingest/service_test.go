package ingest

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"logbook/internal/notes"
	"logbook/internal/testing/dbtest"
	"logbook/internal/workspace"
)

func TestImportDirectoryContextStopsBeforeImportWhenCanceled(t *testing.T) {
	fixture := dbtest.NewWorkspace(t)
	provider := staticWorkspaceProvider{workspace: fixture.Workspace}
	service := NewService(notes.NewService(provider), provider)
	sourceDir := t.TempDir()
	if err := os.WriteFile(filepath.Join(sourceDir, "note.md"), []byte("body"), 0o600); err != nil {
		t.Fatalf("WriteFile() error = %v", err)
	}
	ctx, cancel := context.WithCancel(context.Background())
	cancel()

	count, err := service.ImportDirectoryContext(ctx, sourceDir, nil)
	if !errors.Is(err, context.Canceled) {
		t.Fatalf("ImportDirectoryContext() error = %v, want context.Canceled", err)
	}
	if count != 0 {
		t.Fatalf("count = %d, want 0", count)
	}
}

type staticWorkspaceProvider struct {
	workspace *workspace.Workspace
}

func (p staticWorkspaceProvider) Current() (*workspace.Workspace, error) {
	return p.workspace, nil
}

func TestImportFileCopiesMarkdownIntoWorkspaceAndRecordsImport(t *testing.T) {
	fixture := dbtest.NewWorkspace(t)
	service := NewService(notes.NewService(staticWorkspaceProvider{workspace: fixture.Workspace}), staticWorkspaceProvider{workspace: fixture.Workspace})

	sourcePath := filepath.Join(t.TempDir(), "mitochondria.md")
	originalBody := "# Mitochondria\n\nATP powers the cell."
	if err := os.WriteFile(sourcePath, []byte(originalBody), 0o600); err != nil {
		t.Fatalf("WriteFile() error = %v", err)
	}

	imported, err := service.ImportFile(sourcePath)
	if err != nil {
		t.Fatalf("ImportFile() error = %v", err)
	}
	if imported.Source != "markdown" {
		t.Fatalf("imported.Source = %q, want %q", imported.Source, "markdown")
	}
	if imported.SourcePath == "" {
		t.Fatal("imported.SourcePath = empty, want copied markdown path")
	}

	copyPath := filepath.Join(fixture.FilesDir, imported.SourcePath)
	content, err := os.ReadFile(copyPath)
	if err != nil {
		t.Fatalf("ReadFile(%q) error = %v", copyPath, err)
	}
	if string(content) != originalBody {
		t.Fatalf("copied content = %q, want %q", string(content), originalBody)
	}

	sourceContent, err := os.ReadFile(sourcePath)
	if err != nil {
		t.Fatalf("ReadFile(source) error = %v", err)
	}
	if string(sourceContent) != originalBody {
		t.Fatalf("source content changed = %q, want %q", string(sourceContent), originalBody)
	}

	var kind string
	var storedSourcePath string
	var status string
	err = fixture.DB().QueryRow(`SELECT kind, source_path, status FROM imports ORDER BY id DESC LIMIT 1`).Scan(&kind, &storedSourcePath, &status)
	if err != nil {
		t.Fatalf("imports query error = %v", err)
	}
	if kind != "markdown-file" {
		t.Fatalf("kind = %q, want %q", kind, "markdown-file")
	}
	if storedSourcePath != filepath.Base(sourcePath) {
		t.Fatalf("storedSourcePath = %q, want basename %q", storedSourcePath, filepath.Base(sourcePath))
	}
	if status != "completed" {
		t.Fatalf("status = %q, want %q", status, "completed")
	}
}

func TestImportFileMarksTxtSourcesAsTxtNotes(t *testing.T) {
	fixture := dbtest.NewWorkspace(t)
	service := NewService(notes.NewService(staticWorkspaceProvider{workspace: fixture.Workspace}), staticWorkspaceProvider{workspace: fixture.Workspace})

	sourcePath := filepath.Join(t.TempDir(), "chapter.txt")
	if err := os.WriteFile(sourcePath, []byte("ATP and enzymes"), 0o600); err != nil {
		t.Fatalf("WriteFile() error = %v", err)
	}

	imported, err := service.ImportFile(sourcePath)
	if err != nil {
		t.Fatalf("ImportFile() error = %v", err)
	}
	if imported.Source != "txt" {
		t.Fatalf("imported.Source = %q, want %q", imported.Source, "txt")
	}
	if filepath.Ext(imported.SourcePath) != ".md" {
		t.Fatalf("filepath.Ext(imported.SourcePath) = %q, want %q", filepath.Ext(imported.SourcePath), ".md")
	}
	if imported.Title != "Chapter" {
		t.Fatalf("imported.Title = %q, want %q", imported.Title, "Chapter")
	}
}

func TestImportDirectoryCopiesVaultMarkdownWithoutChangingSourceFiles(t *testing.T) {
	fixture := dbtest.NewWorkspace(t)
	service := NewService(notes.NewService(staticWorkspaceProvider{workspace: fixture.Workspace}), staticWorkspaceProvider{workspace: fixture.Workspace})
	vaultDir := t.TempDir()
	nestedDir := filepath.Join(vaultDir, "Biology")
	if err := os.MkdirAll(nestedDir, 0o755); err != nil {
		t.Fatalf("MkdirAll() error = %v", err)
	}

	firstPath := filepath.Join(vaultDir, "mitochondria.md")
	secondPath := filepath.Join(nestedDir, "glycolysis.markdown")
	ignoredPath := filepath.Join(vaultDir, "chapter.txt")
	firstBody := "# Mitochondria\n\nATP powers the cell."
	secondBody := "# Glycolysis\n\nGlucose becomes pyruvate."
	if err := os.WriteFile(firstPath, []byte(firstBody), 0o600); err != nil {
		t.Fatalf("WriteFile(first) error = %v", err)
	}
	if err := os.WriteFile(secondPath, []byte(secondBody), 0o600); err != nil {
		t.Fatalf("WriteFile(second) error = %v", err)
	}
	if err := os.WriteFile(ignoredPath, []byte("ignore me"), 0o600); err != nil {
		t.Fatalf("WriteFile(ignored) error = %v", err)
	}

	var progress []Progress
	importedCount, err := service.ImportDirectory(vaultDir, func(update Progress) {
		progress = append(progress, update)
	})
	if err != nil {
		t.Fatalf("ImportDirectory() error = %v", err)
	}
	if importedCount != 2 {
		t.Fatalf("importedCount = %d, want %d", importedCount, 2)
	}
	if len(progress) != 2 {
		t.Fatalf("len(progress) = %d, want %d", len(progress), 2)
	}
	if progress[0].Current != 1 || progress[0].Total != 2 {
		t.Fatalf("first progress = %#v, want current 1 total 2", progress[0])
	}
	if progress[1].Current != 2 || progress[1].Total != 2 {
		t.Fatalf("second progress = %#v, want current 2 total 2", progress[1])
	}
	if !strings.HasSuffix(progress[0].CurrentFile, "glycolysis.markdown") {
		t.Fatalf("progress[0].CurrentFile = %q, want sorted nested markdown first", progress[0].CurrentFile)
	}

	summaries, err := service.notes.List()
	if err != nil {
		t.Fatalf("notes.List() error = %v", err)
	}
	if len(summaries) != 2 {
		t.Fatalf("len(summaries) = %d, want %d", len(summaries), 2)
	}

	storedFirst, err := os.ReadFile(firstPath)
	if err != nil {
		t.Fatalf("ReadFile(first) error = %v", err)
	}
	storedSecond, err := os.ReadFile(secondPath)
	if err != nil {
		t.Fatalf("ReadFile(second) error = %v", err)
	}
	if string(storedFirst) != firstBody {
		t.Fatalf("first source changed = %q, want %q", string(storedFirst), firstBody)
	}
	if string(storedSecond) != secondBody {
		t.Fatalf("second source changed = %q, want %q", string(storedSecond), secondBody)
	}

	var importsCount int
	if err := fixture.DB().QueryRow(`SELECT COUNT(*) FROM imports WHERE kind = ?`, "obsidian-note").Scan(&importsCount); err != nil {
		t.Fatalf("imports count query error = %v", err)
	}
	if importsCount != 2 {
		t.Fatalf("importsCount = %d, want %d", importsCount, 2)
	}
}

func TestImportFileRejectsPathTraversal(t *testing.T) {
	fixture := dbtest.NewWorkspace(t)
	service := NewService(notes.NewService(staticWorkspaceProvider{workspace: fixture.Workspace}), staticWorkspaceProvider{workspace: fixture.Workspace})

	vaultDir := t.TempDir()
	realFile := filepath.Join(vaultDir, "real.md")
	if err := os.WriteFile(realFile, []byte("# Real"), 0o600); err != nil {
		t.Fatalf("WriteFile() error = %v", err)
	}

	traversalPath := vaultDir + "/sub/../../" + filepath.Base(vaultDir) + "/real.md"
	if _, err := service.ImportFile(traversalPath); err == nil {
		t.Fatal("ImportFile() error = nil, want path traversal rejection")
	}
}

func TestImportFileRejectsPDFUntilExtractionExists(t *testing.T) {
	fixture := dbtest.NewWorkspace(t)
	service := NewService(notes.NewService(staticWorkspaceProvider{workspace: fixture.Workspace}), staticWorkspaceProvider{workspace: fixture.Workspace})

	sourcePath := filepath.Join(t.TempDir(), "chapter.pdf")
	if err := os.WriteFile(sourcePath, []byte("%PDF-1.4 fake"), 0o600); err != nil {
		t.Fatalf("WriteFile() error = %v", err)
	}

	_, err := service.ImportFile(sourcePath)
	if err == nil {
		t.Fatal("ImportFile() error = nil, want PDF rejection")
	}
	if !strings.Contains(err.Error(), "PDF text extraction is not available yet") {
		t.Fatalf("ImportFile() error = %v, want PDF extraction message", err)
	}
}

func TestImportDirectoryRejectsPathTraversal(t *testing.T) {
	fixture := dbtest.NewWorkspace(t)
	service := NewService(notes.NewService(staticWorkspaceProvider{workspace: fixture.Workspace}), staticWorkspaceProvider{workspace: fixture.Workspace})

	vaultDir := t.TempDir()
	if err := os.WriteFile(filepath.Join(vaultDir, "real.md"), []byte("# Real"), 0o600); err != nil {
		t.Fatalf("WriteFile() error = %v", err)
	}

	traversalRoot := vaultDir + "/sub/../../" + filepath.Base(vaultDir)
	if _, err := service.ImportDirectory(traversalRoot, nil); err == nil {
		t.Fatal("ImportDirectory() error = nil, want path traversal rejection")
	}
}

func TestCollectMarkdownFilesSkipsSymlinkFiles(t *testing.T) {
	vaultDir := t.TempDir()
	realFile := filepath.Join(vaultDir, "real.md")
	if err := os.WriteFile(realFile, []byte("# Real"), 0o600); err != nil {
		t.Fatalf("WriteFile() error = %v", err)
	}

	symlinkTarget := filepath.Join(t.TempDir(), "outside.md")
	if err := os.WriteFile(symlinkTarget, []byte("# Outside"), 0o600); err != nil {
		t.Fatalf("WriteFile() error = %v", err)
	}
	symlinkPath := filepath.Join(vaultDir, "escaped.md")
	if err := os.Symlink(symlinkTarget, symlinkPath); err != nil {
		t.Skip("symlink not supported on this platform")
	}

	files, err := collectMarkdownFiles(vaultDir)
	if err != nil {
		t.Fatalf("collectMarkdownFiles() error = %v", err)
	}
	if len(files) != 1 {
		t.Fatalf("len(files) = %d, want %d (symlink should be skipped)", len(files), 1)
	}
	if files[0] != realFile {
		t.Fatalf("files[0] = %q, want %q", files[0], realFile)
	}
}

func TestImportDirectoryPreservesFolderStructure(t *testing.T) {
	fixture := dbtest.NewWorkspace(t)
	service := NewService(notes.NewService(staticWorkspaceProvider{workspace: fixture.Workspace}), staticWorkspaceProvider{workspace: fixture.Workspace})
	vaultDir := t.TempDir()
	nestedDir := filepath.Join(vaultDir, "Biology")
	if err := os.MkdirAll(nestedDir, 0o755); err != nil {
		t.Fatalf("MkdirAll() error = %v", err)
	}
	if err := os.WriteFile(filepath.Join(nestedDir, "cells.md"), []byte("# Cells"), 0o600); err != nil {
		t.Fatalf("WriteFile() error = %v", err)
	}

	importedCount, err := service.ImportDirectory(vaultDir, nil)
	if err != nil {
		t.Fatalf("ImportDirectory() error = %v", err)
	}
	if importedCount != 1 {
		t.Fatalf("importedCount = %d, want %d", importedCount, 1)
	}

	summaries, err := service.notes.List()
	if err != nil {
		t.Fatalf("notes.List() error = %v", err)
	}
	if len(summaries) != 1 {
		t.Fatalf("len(summaries) = %d, want %d", len(summaries), 1)
	}

	note, err := service.notes.Get(summaries[0].ID)
	if err != nil {
		t.Fatalf("notes.Get() error = %v", err)
	}

	vaultFilePath := filepath.Join(fixture.FilesDir, note.SourcePath)
	if _, err := os.Stat(vaultFilePath); err != nil {
		t.Fatalf("vault file %q not found: %v", vaultFilePath, err)
	}

	if !strings.Contains(note.SourcePath, "imports/obsidian/") || !strings.Contains(note.SourcePath, "Biology") || !strings.HasSuffix(note.SourcePath, "cells.md") {
		t.Fatalf("note.SourcePath = %q, want namespaced imports/obsidian/.../Biology/cells.md", note.SourcePath)
	}
}

func TestCollectMarkdownFilesSkipsLogbookDir(t *testing.T) {
	vaultDir := t.TempDir()
	if err := os.MkdirAll(filepath.Join(vaultDir, ".logbook", "attachments"), 0o755); err != nil {
		t.Fatalf("MkdirAll() error = %v", err)
	}
	realFile := filepath.Join(vaultDir, "real.md")
	if err := os.WriteFile(realFile, []byte("# Real"), 0o600); err != nil {
		t.Fatalf("WriteFile() error = %v", err)
	}
	hiddenFile := filepath.Join(vaultDir, ".logbook", "hidden.md")
	if err := os.WriteFile(hiddenFile, []byte("# Hidden"), 0o600); err != nil {
		t.Fatalf("WriteFile(hidden) error = %v", err)
	}

	files, err := collectMarkdownFiles(vaultDir)
	if err != nil {
		t.Fatalf("collectMarkdownFiles() error = %v", err)
	}
	if len(files) != 1 {
		t.Fatalf("len(files) = %d, want %d", len(files), 1)
	}
	if files[0] != realFile {
		t.Fatalf("files[0] = %q, want %q", files[0], realFile)
	}
}

func TestImportFileRejectsOversizedMarkdown(t *testing.T) {
	fixture := dbtest.NewWorkspace(t)
	service := NewService(notes.NewService(staticWorkspaceProvider{workspace: fixture.Workspace}), staticWorkspaceProvider{workspace: fixture.Workspace})

	sourcePath := filepath.Join(t.TempDir(), "huge.md")
	file, err := os.Create(sourcePath)
	if err != nil {
		t.Fatalf("Create() error = %v", err)
	}
	if err := file.Truncate(notes.MaxMarkdownFileBytes + 1); err != nil {
		file.Close()
		t.Fatalf("Truncate() error = %v", err)
	}
	if err := file.Close(); err != nil {
		t.Fatalf("Close() error = %v", err)
	}

	if _, err := service.ImportFile(sourcePath); err == nil {
		t.Fatal("ImportFile() error = nil, want size limit rejection")
	}
}

func TestCollectMarkdownFilesSkipsSymlinkDirectories(t *testing.T) {
	vaultDir := t.TempDir()
	realFile := filepath.Join(vaultDir, "real.md")
	if err := os.WriteFile(realFile, []byte("# Real"), 0o600); err != nil {
		t.Fatalf("WriteFile() error = %v", err)
	}

	outsideDir := t.TempDir()
	secretPath := filepath.Join(outsideDir, "secret.md")
	if err := os.WriteFile(secretPath, []byte("# Secret"), 0o600); err != nil {
		t.Fatalf("WriteFile() error = %v", err)
	}
	linkDir := filepath.Join(vaultDir, "escaped")
	if err := os.Symlink(outsideDir, linkDir); err != nil {
		t.Skipf("symlink not supported on this platform: %v", err)
	}

	files, err := collectMarkdownFiles(vaultDir)
	if err != nil {
		t.Fatalf("collectMarkdownFiles() error = %v", err)
	}
	if len(files) != 1 {
		t.Fatalf("len(files) = %d, want %d (symlink directory should be skipped)", len(files), 1)
	}
	if files[0] != realFile {
		t.Fatalf("files[0] = %q, want %q", files[0], realFile)
	}
}

func TestImportDirectoryRejectsOverlapWithWorkspaceFilesDir(t *testing.T) {
	fixture := dbtest.NewWorkspace(t)
	service := NewService(notes.NewService(staticWorkspaceProvider{workspace: fixture.Workspace}), staticWorkspaceProvider{workspace: fixture.Workspace})

	if err := os.WriteFile(filepath.Join(fixture.FilesDir, "inside.md"), []byte("# Inside"), 0o600); err != nil {
		t.Fatalf("WriteFile() error = %v", err)
	}

	if _, err := service.ImportDirectory(fixture.FilesDir, nil); err == nil {
		t.Fatal("ImportDirectory() error = nil, want overlap rejection")
	}
}
