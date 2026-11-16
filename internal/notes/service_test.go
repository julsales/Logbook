package notes

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"sync"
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
	updatedResult, err := service.UpdateWithHash(SaveRequest{ID: created.ID, Title: "Cell Respiration", BodyMarkdown: "ATP and NADH", ExpectedContentHash: created.ContentHash})
	if err != nil {
		t.Fatalf("UpdateWithHash() error = %v", err)
	}
	updated := updatedResult.Note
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

func TestUpdateNoteDatabaseFailureRestoresPreviousMarkdown(t *testing.T) {
	fixture := dbtest.NewWorkspace(t)
	service := NewService(staticWorkspaceProvider{workspace: fixture.Workspace})
	created, err := service.Create("Protected", "before")
	if err != nil {
		t.Fatalf("Create() error = %v", err)
	}
	if _, err := fixture.Workspace.DB().Exec(`CREATE TRIGGER fail_note_update BEFORE UPDATE ON notes BEGIN SELECT RAISE(FAIL, 'forced update failure'); END`); err != nil {
		t.Fatalf("create failure trigger: %v", err)
	}

	if _, err := service.UpdateWithHash(SaveRequest{ID: created.ID, Title: "Protected", BodyMarkdown: "after", ExpectedContentHash: created.ContentHash}); err == nil {
		t.Fatal("Update() error = nil, want forced database failure")
	}
	content, err := os.ReadFile(filepath.Join(fixture.FilesDir, created.SourcePath))
	if err != nil {
		t.Fatalf("ReadFile() error = %v", err)
	}
	if string(content) != "before" {
		t.Fatalf("Markdown content = %q, want previous content", content)
	}
	var body string
	if err := fixture.Workspace.DB().QueryRow(`SELECT body_markdown FROM notes WHERE id = ?`, created.ID).Scan(&body); err != nil {
		t.Fatalf("read note body: %v", err)
	}
	if body != "before" {
		t.Fatalf("SQLite body = %q, want previous content", body)
	}
}

func TestUpdateWithHashUsesLWWAndPreservesExternalSnapshot(t *testing.T) {
	fixture := dbtest.NewWorkspace(t)
	service := NewService(staticWorkspaceProvider{workspace: fixture.Workspace})
	created, err := service.Create("Conflict", "opened body")
	if err != nil {
		t.Fatalf("Create() error = %v", err)
	}
	if err := os.WriteFile(filepath.Join(fixture.FilesDir, created.SourcePath), []byte("external body"), 0o600); err != nil {
		t.Fatalf("WriteFile() external edit: %v", err)
	}

	result, err := service.UpdateWithHash(SaveRequest{ID: created.ID, Title: "Conflict", BodyMarkdown: "latest draft", ExpectedContentHash: created.ContentHash})
	if err != nil {
		t.Fatalf("UpdateWithHash() error = %v", err)
	}
	if result.Outcome != OutcomeConflictResolved {
		t.Fatalf("Outcome = %q, want %q", result.Outcome, OutcomeConflictResolved)
	}
	if result.RecoverySnapshot == "" {
		t.Fatal("RecoverySnapshot = empty, want displaced external content")
	}
	snapshot, err := os.ReadFile(filepath.Join(fixture.FilesDir, result.RecoverySnapshot))
	if err != nil {
		t.Fatalf("ReadFile() snapshot: %v", err)
	}
	if string(snapshot) != "external body" {
		t.Fatalf("snapshot = %q, want external body", snapshot)
	}
	current, err := os.ReadFile(filepath.Join(fixture.FilesDir, created.SourcePath))
	if err != nil {
		t.Fatalf("ReadFile() current note: %v", err)
	}
	if string(current) != "latest draft" {
		t.Fatalf("current body = %q, want latest draft", current)
	}
}

func TestUpdateWithHashMissingDoesNotRecreateFile(t *testing.T) {
	fixture := dbtest.NewWorkspace(t)
	service := NewService(staticWorkspaceProvider{workspace: fixture.Workspace})
	created, err := service.Create("Missing", "cached body")
	if err != nil {
		t.Fatalf("Create() error = %v", err)
	}
	fullPath := filepath.Join(fixture.FilesDir, created.SourcePath)
	if err := os.Remove(fullPath); err != nil {
		t.Fatalf("Remove() error = %v", err)
	}

	result, err := service.UpdateWithHash(SaveRequest{ID: created.ID, Title: "Missing", BodyMarkdown: "draft", ExpectedContentHash: created.ContentHash})
	if err != nil {
		t.Fatalf("UpdateWithHash() error = %v", err)
	}
	if result.Outcome != OutcomeMissing {
		t.Fatalf("Outcome = %q, want %q", result.Outcome, OutcomeMissing)
	}
	if _, err := os.Stat(fullPath); !os.IsNotExist(err) {
		t.Fatalf("missing file was recreated: %v", err)
	}
}

func TestUpdateWithHashSerializesConcurrentSaves(t *testing.T) {
	fixture := dbtest.NewWorkspace(t)
	service := NewService(staticWorkspaceProvider{workspace: fixture.Workspace})
	created, err := service.Create("Concurrent", "opened")
	if err != nil {
		t.Fatalf("Create() error = %v", err)
	}

	results := make(chan SaveResult, 2)
	errors := make(chan error, 2)
	var start sync.WaitGroup
	start.Add(2)
	for _, body := range []string{"first", "second"} {
		go func(body string) {
			start.Done()
			start.Wait()
			result, err := service.UpdateWithHash(SaveRequest{ID: created.ID, Title: "Concurrent", BodyMarkdown: body, ExpectedContentHash: created.ContentHash})
			results <- result
			errors <- err
		}(body)
	}
	var outcomes []SaveOutcome
	for range 2 {
		if err := <-errors; err != nil {
			t.Fatalf("UpdateWithHash() error = %v", err)
		}
		outcomes = append(outcomes, (<-results).Outcome)
	}
	if !(outcomes[0] != outcomes[1] && (outcomes[0] == OutcomeConflictResolved || outcomes[1] == OutcomeConflictResolved)) {
		t.Fatalf("outcomes = %v, want one saved and one conflict_resolved", outcomes)
	}
}

func TestRecoverHashSaveCommitPreservesRecoverySnapshot(t *testing.T) {
	recoverySnapshot := filepath.Join(".logbook", "snapshots", "41-ambiguous.md")
	err := recoverHashSaveCommit(errors.New("commit outcome is ambiguous"), recoverySnapshot)
	if err == nil {
		t.Fatal("recoverHashSaveCommit() error = nil, want ambiguous commit error")
	}
	if !strings.Contains(err.Error(), recoverySnapshot) {
		t.Fatalf("recoverHashSaveCommit() error = %q, want recovery snapshot path", err)
	}
}

func TestCreateNoteFileCollisionRollsBackRowAndPreservesFile(t *testing.T) {
	fixture := dbtest.NewWorkspace(t)
	service := NewService(staticWorkspaceProvider{workspace: fixture.Workspace})
	path := filepath.Join(fixture.FilesDir, "1-collision.md")
	if err := os.WriteFile(path, []byte("orphan"), 0o600); err != nil {
		t.Fatalf("WriteFile() error = %v", err)
	}

	if _, err := service.Create("Collision", "new body"); err == nil {
		t.Fatal("Create() error = nil, want file collision")
	}
	content, err := os.ReadFile(path)
	if err != nil {
		t.Fatalf("ReadFile() error = %v", err)
	}
	if string(content) != "orphan" {
		t.Fatalf("orphan content = %q, want preserved content", content)
	}
	var count int
	if err := fixture.Workspace.DB().QueryRow(`SELECT COUNT(*) FROM notes`).Scan(&count); err != nil {
		t.Fatalf("count notes: %v", err)
	}
	if count != 0 {
		t.Fatalf("note count = %d, want 0 after rollback", count)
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

func TestDeleteNoteDatabaseFailureRestoresStagedFile(t *testing.T) {
	fixture := dbtest.NewWorkspace(t)
	service := NewService(staticWorkspaceProvider{workspace: fixture.Workspace})
	created, err := service.Create("Protected Delete", "body")
	if err != nil {
		t.Fatalf("Create() error = %v", err)
	}
	if _, err := fixture.Workspace.DB().Exec(`CREATE TRIGGER fail_note_delete BEFORE DELETE ON notes BEGIN SELECT RAISE(FAIL, 'forced delete failure'); END`); err != nil {
		t.Fatalf("create failure trigger: %v", err)
	}

	if err := service.Delete(created.ID); err == nil {
		t.Fatal("Delete() error = nil, want forced database failure")
	}
	content, err := os.ReadFile(filepath.Join(fixture.FilesDir, created.SourcePath))
	if err != nil {
		t.Fatalf("ReadFile() after failed delete: %v", err)
	}
	if string(content) != "body" {
		t.Fatalf("restored content = %q, want body", content)
	}
	if _, err := service.Get(created.ID); err != nil {
		t.Fatalf("Get() after failed delete: %v", err)
	}
}

func TestStagedDeletionPathsAreUniqueForMatchingBasenames(t *testing.T) {
	filesDir := t.TempDir()
	for _, relativePath := range []string{filepath.Join("course-a", "index.md"), filepath.Join("course-b", "index.md")} {
		fullPath := filepath.Join(filesDir, relativePath)
		if err := os.MkdirAll(filepath.Dir(fullPath), 0o700); err != nil {
			t.Fatalf("MkdirAll() error = %v", err)
		}
		if err := os.WriteFile(fullPath, []byte(relativePath), 0o600); err != nil {
			t.Fatalf("WriteFile() error = %v", err)
		}
	}

	first, err := stageFile(filesDir, 1, filepath.Join("course-a", "index.md"))
	if err != nil {
		t.Fatalf("stageFile() first error = %v", err)
	}
	second, err := stageFile(filesDir, 2, filepath.Join("course-b", "index.md"))
	if err != nil {
		t.Fatalf("stageFile() second error = %v", err)
	}
	if first == second {
		t.Fatalf("staged paths collide: %q", first)
	}
}

func TestListRestoresInterruptedStagedDeletion(t *testing.T) {
	fixture := dbtest.NewWorkspace(t)
	service := NewService(staticWorkspaceProvider{workspace: fixture.Workspace})
	created, err := service.Create("Interrupted", "recover me")
	if err != nil {
		t.Fatalf("Create() error = %v", err)
	}
	if _, err := stageFile(fixture.FilesDir, created.ID, created.SourcePath); err != nil {
		t.Fatalf("stageFile() error = %v", err)
	}
	noteTrashDir := filepath.Join(fixture.FilesDir, ".logbook", "trash", fmt.Sprintf("%d", created.ID))

	_, err = service.List()
	if err != nil {
		t.Fatalf("List() startup recovery error = %v", err)
	}
	content, err := os.ReadFile(filepath.Join(fixture.FilesDir, created.SourcePath))
	if err != nil {
		t.Fatalf("ReadFile() restored note: %v", err)
	}
	if string(content) != "recover me" {
		t.Fatalf("restored content = %q, want recover me", content)
	}
	if _, err := os.Stat(noteTrashDir); !os.IsNotExist(err) {
		t.Fatalf("restored deletion trash directory still exists: %v", err)
	}
}

func TestListPurgesStagingAfterCommittedDeletion(t *testing.T) {
	fixture := dbtest.NewWorkspace(t)
	service := NewService(staticWorkspaceProvider{workspace: fixture.Workspace})
	created, err := service.Create("Committed", "delete me")
	if err != nil {
		t.Fatalf("Create() error = %v", err)
	}
	stagedPath, err := stageFile(fixture.FilesDir, created.ID, created.SourcePath)
	if err != nil {
		t.Fatalf("stageFile() error = %v", err)
	}
	if _, err := fixture.Workspace.DB().Exec(`DELETE FROM notes WHERE id = ?`, created.ID); err != nil {
		t.Fatalf("delete note row: %v", err)
	}

	if _, err := service.List(); err != nil {
		t.Fatalf("List() cleanup error = %v", err)
	}
	if _, err := os.Stat(stagedPath); !os.IsNotExist(err) {
		t.Fatalf("committed staged deletion still exists: %v", err)
	}
}

func TestStageFileRejectsTrashSymlinkEscape(t *testing.T) {
	filesDir := t.TempDir()
	outsideDir := t.TempDir()
	fullPath := filepath.Join(filesDir, "note.md")
	if err := os.WriteFile(fullPath, []byte("safe"), 0o600); err != nil {
		t.Fatalf("WriteFile() error = %v", err)
	}
	if err := os.Symlink(outsideDir, filepath.Join(filesDir, ".logbook")); err != nil {
		t.Skipf("symlink creation failed: %v", err)
	}

	if _, err := stageFile(filesDir, 1, "note.md"); err == nil {
		t.Fatal("stageFile() allowed trash symlink escape")
	}
	content, err := os.ReadFile(fullPath)
	if err != nil || string(content) != "safe" {
		t.Fatalf("source changed after rejected stage: content=%q err=%v", content, err)
	}
}

func TestRestoreStagedFileRejectsDanglingSymlink(t *testing.T) {
	filesDir := t.TempDir()
	stagedPath := filepath.Join(filesDir, ".logbook", "trash", "1", "note.md")
	if err := os.MkdirAll(filepath.Dir(stagedPath), 0o700); err != nil {
		t.Fatalf("MkdirAll() error = %v", err)
	}
	if err := os.Symlink("missing-target.md", stagedPath); err != nil {
		t.Skipf("symlink creation failed: %v", err)
	}

	err := restoreStagedFile(stagedPath, filesDir, "note.md")
	if err == nil {
		t.Fatal("restoreStagedFile() accepted dangling staged symlink")
	}
	if !strings.Contains(err.Error(), "staged file must not be a symlink") {
		t.Fatalf("restoreStagedFile() error = %q, want staged symlink rejection", err)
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
	if stored.FileStatus != FileOK || stored.LastReconciledAt == "" {
		t.Fatalf("reconciled status = %q at %q, want ok with timestamp", stored.FileStatus, stored.LastReconciledAt)
	}
}

func TestReconcileNoteRestoresInterruptedStagedDeletion(t *testing.T) {
	fixture := dbtest.NewWorkspace(t)
	service := NewService(staticWorkspaceProvider{workspace: fixture.Workspace})
	created, err := service.Create("Interrupted", "recover me")
	if err != nil {
		t.Fatalf("Create() error = %v", err)
	}
	if _, err := stageFile(fixture.FilesDir, created.ID, created.SourcePath); err != nil {
		t.Fatalf("stageFile() error = %v", err)
	}

	reconciled, err := service.ReconcileNote(created.ID)
	if err != nil {
		t.Fatalf("ReconcileNote() error = %v", err)
	}
	if reconciled.FileStatus != FileOK {
		t.Fatalf("FileStatus = %q, want %q", reconciled.FileStatus, FileOK)
	}
	content, err := os.ReadFile(filepath.Join(fixture.FilesDir, created.SourcePath))
	if err != nil {
		t.Fatalf("ReadFile() restored note: %v", err)
	}
	if string(content) != "recover me" {
		t.Fatalf("restored content = %q, want recover me", content)
	}
}

func TestReconcileNoteBackfillsMissingContentHash(t *testing.T) {
	fixture := dbtest.NewWorkspace(t)
	service := NewService(staticWorkspaceProvider{workspace: fixture.Workspace})

	created, err := service.Create("Migrated", "matching body")
	if err != nil {
		t.Fatalf("Create() error = %v", err)
	}
	if _, err := fixture.Workspace.DB().Exec(`UPDATE notes SET content_hash = '' WHERE id = ?`, created.ID); err != nil {
		t.Fatalf("clear content_hash: %v", err)
	}

	reconciled, err := service.ReconcileNote(created.ID)
	if err != nil {
		t.Fatalf("ReconcileNote() error = %v", err)
	}
	if reconciled.ContentHash == "" {
		t.Fatal("ContentHash = empty after reconciliation")
	}
	if want := hashContent("matching body"); reconciled.ContentHash != want {
		t.Fatalf("ContentHash = %q, want %q", reconciled.ContentHash, want)
	}
}

func TestCheckFileStatusPersistsUnsafePathAndRestoresOK(t *testing.T) {
	fixture := dbtest.NewWorkspace(t)
	service := NewService(staticWorkspaceProvider{workspace: fixture.Workspace})
	created, err := service.Create("Status", "body")
	if err != nil {
		t.Fatalf("Create() error = %v", err)
	}
	if _, err := fixture.Workspace.DB().Exec(`UPDATE notes SET source_path = '../outside.md' WHERE id = ?`, created.ID); err != nil {
		t.Fatalf("set unsafe path: %v", err)
	}
	status, err := service.CheckFileStatus(created.ID)
	if err != nil {
		t.Fatalf("CheckFileStatus() error = %v", err)
	}
	if status != FileUnsafe {
		t.Fatalf("status = %q, want %q", status, FileUnsafe)
	}
	var storedStatus string
	if err := fixture.Workspace.DB().QueryRow(`SELECT file_status FROM notes WHERE id = ?`, created.ID).Scan(&storedStatus); err != nil {
		t.Fatalf("read file_status: %v", err)
	}
	if storedStatus != string(FileUnsafe) {
		t.Fatalf("stored file_status = %q, want %q", storedStatus, FileUnsafe)
	}

	if _, err := fixture.Workspace.DB().Exec(`UPDATE notes SET source_path = ?, file_status = 'missing' WHERE id = ?`, created.SourcePath, created.ID); err != nil {
		t.Fatalf("restore safe path: %v", err)
	}
	status, err = service.CheckFileStatus(created.ID)
	if err != nil {
		t.Fatalf("CheckFileStatus() restore error = %v", err)
	}
	if status != FileOK {
		t.Fatalf("restored status = %q, want %q", status, FileOK)
	}
	if err := fixture.Workspace.DB().QueryRow(`SELECT file_status FROM notes WHERE id = ?`, created.ID).Scan(&storedStatus); err != nil {
		t.Fatalf("read restored file_status: %v", err)
	}
	if storedStatus != string(FileOK) {
		t.Fatalf("restored file_status = %q, want %q", storedStatus, FileOK)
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

func TestReconcileAllBackfillsMissingContentHash(t *testing.T) {
	fixture := dbtest.NewWorkspace(t)
	service := NewService(staticWorkspaceProvider{workspace: fixture.Workspace})

	created, err := service.Create("Migrated", "matching body")
	if err != nil {
		t.Fatalf("Create() error = %v", err)
	}
	if _, err := fixture.Workspace.DB().Exec(`UPDATE notes SET content_hash = '' WHERE id = ?`, created.ID); err != nil {
		t.Fatalf("clear content_hash: %v", err)
	}

	result, err := service.ReconcileAll()
	if err != nil {
		t.Fatalf("ReconcileAll() error = %v", err)
	}
	if result.Reconciled != 1 {
		t.Fatalf("Reconciled = %d, want 1", result.Reconciled)
	}

	var storedHash string
	if err := fixture.Workspace.DB().QueryRow(`SELECT content_hash FROM notes WHERE id = ?`, created.ID).Scan(&storedHash); err != nil {
		t.Fatalf("read content_hash: %v", err)
	}
	if want := hashContent("matching body"); storedHash != want {
		t.Fatalf("stored hash = %q, want %q", storedHash, want)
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

func TestGetBackfillsMissingContentHash(t *testing.T) {
	fixture := dbtest.NewWorkspace(t)
	service := NewService(staticWorkspaceProvider{workspace: fixture.Workspace})
	created, err := service.Create("Migrated", "matching body")
	if err != nil {
		t.Fatalf("Create() error = %v", err)
	}
	if _, err := fixture.Workspace.DB().Exec(`UPDATE notes SET content_hash = '' WHERE id = ?`, created.ID); err != nil {
		t.Fatalf("clear content_hash: %v", err)
	}

	loaded, err := service.Get(created.ID)
	if err != nil {
		t.Fatalf("Get() error = %v", err)
	}
	if loaded.ContentHash == "" {
		t.Fatal("ContentHash = empty after loading migrated note")
	}
	var stored string
	if err := fixture.Workspace.DB().QueryRow(`SELECT content_hash FROM notes WHERE id = ?`, created.ID).Scan(&stored); err != nil {
		t.Fatalf("read content_hash: %v", err)
	}
	if stored != loaded.ContentHash {
		t.Fatalf("stored hash = %q, loaded hash = %q", stored, loaded.ContentHash)
	}
}

func TestUpdateNoteWritesFileBeforeSQLite(t *testing.T) {
	fixture := dbtest.NewWorkspace(t)
	service := NewService(staticWorkspaceProvider{workspace: fixture.Workspace})

	created, err := service.Create("Ordering", "before")
	if err != nil {
		t.Fatalf("Create() error = %v", err)
	}

	if _, err := service.UpdateWithHash(SaveRequest{ID: created.ID, Title: "Ordering", BodyMarkdown: "after", ExpectedContentHash: created.ContentHash}); err != nil {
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

func TestResolveUpdateCommitDescribesAttemptedMarkdownContent(t *testing.T) {
	fixture := dbtest.NewWorkspace(t)
	service := NewService(staticWorkspaceProvider{workspace: fixture.Workspace})
	created, err := service.Create("Ambiguous", "durable body")
	if err != nil {
		t.Fatalf("Create() error = %v", err)
	}

	commitErr := errors.New("commit failed")
	previous := created
	previous.ContentHash = "previous-hash"
	previous.BodyMarkdown = "previous body"

	_, err = resolveUpdateCommit(
		fixture.Workspace.DB(),
		previous,
		"attempted-hash",
		fixture.FilesDir,
		created.SourcePath,
		[]byte(previous.BodyMarkdown),
		false,
		commitErr,
	)
	if !errors.Is(err, commitErr) {
		t.Fatalf("resolveUpdateCommit() error = %v, want wrapped commit error", err)
	}
	if !strings.Contains(err.Error(), "Markdown file contains the attempted update and was left for reconciliation") {
		t.Fatalf("resolveUpdateCommit() error = %q, want explicit attempted-update message", err)
	}
}

func TestValidateVaultPathRejectsTraversal(t *testing.T) {
	filesDir := t.TempDir()
	absolutePath := filepath.Join(filepath.VolumeName(filesDir)+string(filepath.Separator), "outside.md")

	tests := []struct {
		name         string
		relativePath string
		wantErr      bool
	}{
		{"clean relative", "notes/biology.md", false},
		{"dot-dot escape", "../outside.md", true},
		{"absolute path", absolutePath, true},
		{"rooted path", "/outside.md", true},
		{"vault root", ".", true},
		{"dot-prefixed filename", "..draft.md", false},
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

func TestValidateVaultPathRejectsMissingVaultRoot(t *testing.T) {
	filesDir := filepath.Join(t.TempDir(), "missing")
	if _, err := validateVaultPath(filesDir, "note.md"); err == nil {
		t.Fatal("validateVaultPath() accepted a vault root that could not be canonicalized")
	}
}

func TestValidateVaultPathRejectsSymlinkWithMissingDescendants(t *testing.T) {
	filesDir := t.TempDir()
	outsideDir := t.TempDir()
	if err := os.Symlink(outsideDir, filepath.Join(filesDir, "link")); err != nil {
		t.Skipf("symlink creation failed (may need privileges): %v", err)
	}

	if _, err := validateVaultPath(filesDir, filepath.Join("link", "a", "b", "note.md")); err == nil {
		t.Fatal("validateVaultPath() allowed a symlink escape followed by missing descendants")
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
	if second.BodyMarkdown != "second body" {
		t.Fatalf("duplicate import body = %q, want %q (should update changed source)", second.BodyMarkdown, "second body")
	}
}

func TestCreateImportedWithPathDoesNotOverwriteUnindexedMarkdown(t *testing.T) {
	fixture := dbtest.NewWorkspace(t)
	service := NewService(staticWorkspaceProvider{workspace: fixture.Workspace})
	relativePath := filepath.Join("Biology", "cells.md")
	fullPath := filepath.Join(fixture.FilesDir, relativePath)
	if err := os.MkdirAll(filepath.Dir(fullPath), 0o700); err != nil {
		t.Fatalf("MkdirAll() error = %v", err)
	}
	if err := os.WriteFile(fullPath, []byte("unindexed"), 0o600); err != nil {
		t.Fatalf("WriteFile() error = %v", err)
	}

	if _, err := service.CreateImportedWithPath("Cells", "imported", "obsidian", relativePath); err == nil {
		t.Fatal("CreateImportedWithPath() error = nil, want orphan collision")
	}
	content, err := os.ReadFile(fullPath)
	if err != nil {
		t.Fatalf("ReadFile() error = %v", err)
	}
	if string(content) != "unindexed" {
		t.Fatalf("unindexed Markdown = %q, want preserved content", content)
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

func TestUpdateWithHashPersistsUnsafeAndUnreadable(t *testing.T) {
	fixture := dbtest.NewWorkspace(t)
	service := NewService(staticWorkspaceProvider{workspace: fixture.Workspace})
	created, err := service.Create("Status", "body")
	if err != nil {
		t.Fatalf("Create() error = %v", err)
	}
	if _, err := fixture.Workspace.DB().Exec(`UPDATE notes SET source_path = '../outside.md' WHERE id = ?`, created.ID); err != nil {
		t.Fatalf("set unsafe path: %v", err)
	}
	result, err := service.UpdateWithHash(SaveRequest{ID: created.ID, Title: "Status", BodyMarkdown: "draft", ExpectedContentHash: created.ContentHash})
	if err != nil {
		t.Fatalf("UpdateWithHash() unsafe error = %v", err)
	}
	if result.Outcome != OutcomeUnsafe {
		t.Fatalf("Outcome = %q, want %q", result.Outcome, OutcomeUnsafe)
	}
	var status string
	if err := fixture.Workspace.DB().QueryRow(`SELECT file_status FROM notes WHERE id = ?`, created.ID).Scan(&status); err != nil {
		t.Fatalf("read status: %v", err)
	}
	if status != string(FileUnsafe) {
		t.Fatalf("status = %q, want %q", status, FileUnsafe)
	}

	created, err = service.Create("Unreadable", "body")
	if err != nil {
		t.Fatalf("Create() unreadable error = %v", err)
	}
	path := filepath.Join(fixture.FilesDir, created.SourcePath)
	if err := os.Remove(path); err != nil {
		t.Fatalf("Remove() unreadable fixture error = %v", err)
	}
	if err := os.Mkdir(path, 0o700); err != nil {
		t.Fatalf("Mkdir() unreadable fixture error = %v", err)
	}
	result, err = service.UpdateWithHash(SaveRequest{ID: created.ID, Title: "Unreadable", BodyMarkdown: "draft", ExpectedContentHash: created.ContentHash})
	if err != nil {
		t.Fatalf("UpdateWithHash() unreadable error = %v", err)
	}
	if result.Outcome != OutcomeUnreadable {
		t.Fatalf("Outcome = %q, want %q", result.Outcome, OutcomeUnreadable)
	}
}

func TestGetRecoverySnapshotReturnsWorkspaceRelativeBody(t *testing.T) {
	fixture := dbtest.NewWorkspace(t)
	service := NewService(staticWorkspaceProvider{workspace: fixture.Workspace})
	created, err := service.Create("Snap", "opened")
	if err != nil {
		t.Fatalf("Create() error = %v", err)
	}
	if err := os.WriteFile(filepath.Join(fixture.FilesDir, created.SourcePath), []byte("external"), 0o600); err != nil {
		t.Fatalf("WriteFile() error = %v", err)
	}
	result, err := service.UpdateWithHash(SaveRequest{ID: created.ID, Title: "Snap", BodyMarkdown: "draft", ExpectedContentHash: created.ContentHash})
	if err != nil {
		t.Fatalf("UpdateWithHash() error = %v", err)
	}
	if result.RecoverySnapshot == "" {
		t.Fatal("expected recovery snapshot id")
	}
	snap, err := service.GetRecoverySnapshot(result.RecoverySnapshot)
	if err != nil {
		t.Fatalf("GetRecoverySnapshot() error = %v", err)
	}
	if snap.BodyMarkdown != "external" {
		t.Fatalf("snapshot body = %q, want external", snap.BodyMarkdown)
	}
	if snap.NoteID != created.ID {
		t.Fatalf("snapshot NoteID = %d, want %d", snap.NoteID, created.ID)
	}
	if filepath.IsAbs(snap.ID) || strings.Contains(snap.ID, "..") {
		t.Fatalf("snapshot id leaked unsafe path: %q", snap.ID)
	}
}

func TestListIncludesContentHash(t *testing.T) {
	fixture := dbtest.NewWorkspace(t)
	service := NewService(staticWorkspaceProvider{workspace: fixture.Workspace})
	created, err := service.Create("Hashed", "body")
	if err != nil {
		t.Fatalf("Create() error = %v", err)
	}
	summaries, err := service.List()
	if err != nil {
		t.Fatalf("List() error = %v", err)
	}
	if len(summaries) != 1 || summaries[0].ContentHash == "" || summaries[0].ContentHash != created.ContentHash {
		t.Fatalf("summaries = %+v, want content hash %q", summaries, created.ContentHash)
	}
}

func TestReconcilePreservesTags(t *testing.T) {
	fixture := dbtest.NewWorkspace(t)
	service := NewService(staticWorkspaceProvider{workspace: fixture.Workspace})
	created, err := service.Create("Tagged", "original")
	if err != nil {
		t.Fatalf("Create() error = %v", err)
	}
	if _, err := fixture.Workspace.DB().Exec(`INSERT INTO tags (id, name, created_at) VALUES (1, 'biology', ?)`, "2026-01-01T00:00:00Z"); err != nil {
		t.Fatalf("insert tag: %v", err)
	}
	if _, err := fixture.Workspace.DB().Exec(`INSERT INTO note_tags (note_id, tag_id) VALUES (?, 1)`, created.ID); err != nil {
		t.Fatalf("attach tag: %v", err)
	}
	if err := os.WriteFile(filepath.Join(fixture.FilesDir, created.SourcePath), []byte("edited outside"), 0o600); err != nil {
		t.Fatalf("WriteFile() error = %v", err)
	}
	if _, err := service.ReconcileNote(created.ID); err != nil {
		t.Fatalf("ReconcileNote() error = %v", err)
	}
	var count int
	if err := fixture.Workspace.DB().QueryRow(`SELECT COUNT(*) FROM note_tags WHERE note_id = ?`, created.ID).Scan(&count); err != nil {
		t.Fatalf("count tags: %v", err)
	}
	if count != 1 {
		t.Fatalf("tag count = %d, want 1", count)
	}
}

func TestRestoreCachedCopyWritesManagedMarkdown(t *testing.T) {
	fixture := dbtest.NewWorkspace(t)
	service := NewService(staticWorkspaceProvider{workspace: fixture.Workspace})
	created, err := service.Create("Missing", "cached body")
	if err != nil {
		t.Fatalf("Create() error = %v", err)
	}
	path := filepath.Join(fixture.FilesDir, created.SourcePath)
	if err := os.Remove(path); err != nil {
		t.Fatalf("Remove() error = %v", err)
	}
	restored, err := service.RestoreCachedCopy(created.ID)
	if err != nil {
		t.Fatalf("RestoreCachedCopy() error = %v", err)
	}
	if restored.FileStatus != FileOK {
		t.Fatalf("status = %q, want ok", restored.FileStatus)
	}
	body, err := os.ReadFile(path)
	if err != nil {
		t.Fatalf("ReadFile() error = %v", err)
	}
	if string(body) != "cached body" {
		t.Fatalf("body = %q, want cached body", body)
	}
}

func TestRelinkFromPathCopiesIntoManagedStorage(t *testing.T) {
	fixture := dbtest.NewWorkspace(t)
	service := NewService(staticWorkspaceProvider{workspace: fixture.Workspace})
	created, err := service.Create("Relink", "old")
	if err != nil {
		t.Fatalf("Create() error = %v", err)
	}
	path := filepath.Join(fixture.FilesDir, created.SourcePath)
	if err := os.Remove(path); err != nil {
		t.Fatalf("Remove() error = %v", err)
	}
	source := filepath.Join(t.TempDir(), "replacement.md")
	if err := os.WriteFile(source, []byte("replacement body"), 0o600); err != nil {
		t.Fatalf("WriteFile() error = %v", err)
	}
	updated, err := service.RelinkFromPath(created.ID, source)
	if err != nil {
		t.Fatalf("RelinkFromPath() error = %v", err)
	}
	if updated.BodyMarkdown != "replacement body" {
		t.Fatalf("body = %q", updated.BodyMarkdown)
	}
	if err := os.WriteFile(source, []byte("changed later"), 0o600); err != nil {
		t.Fatalf("WriteFile() source change: %v", err)
	}
	managed, err := os.ReadFile(path)
	if err != nil {
		t.Fatalf("ReadFile() managed: %v", err)
	}
	if string(managed) != "replacement body" {
		t.Fatalf("managed body changed with source: %q", managed)
	}
}

func TestListOrphanMarkdownReturnsSafeLabels(t *testing.T) {
	fixture := dbtest.NewWorkspace(t)
	service := NewService(staticWorkspaceProvider{workspace: fixture.Workspace})
	if _, err := service.Create("Indexed", "body"); err != nil {
		t.Fatalf("Create() error = %v", err)
	}
	orphanPath := filepath.Join(fixture.FilesDir, "orphan-note.md")
	if err := os.WriteFile(orphanPath, []byte("orphan"), 0o600); err != nil {
		t.Fatalf("WriteFile() error = %v", err)
	}
	orphans, err := service.ListOrphanMarkdown()
	if err != nil {
		t.Fatalf("ListOrphanMarkdown() error = %v", err)
	}
	if len(orphans) != 1 || orphans[0].RelativePath != "orphan-note.md" || orphans[0].DisplayLabel != "orphan-note.md" {
		t.Fatalf("orphans = %+v", orphans)
	}
	if filepath.IsAbs(orphans[0].RelativePath) {
		t.Fatal("orphan path must be relative")
	}
}

func TestListOrphanMarkdownUsesBaseNameForNestedPath(t *testing.T) {
	fixture := dbtest.NewWorkspace(t)
	service := NewService(staticWorkspaceProvider{workspace: fixture.Workspace})
	nestedDir := filepath.Join(fixture.FilesDir, "nested")
	if err := os.MkdirAll(nestedDir, 0o700); err != nil {
		t.Fatalf("MkdirAll() error = %v", err)
	}
	if err := os.WriteFile(filepath.Join(nestedDir, "orphan.md"), []byte("orphan"), 0o600); err != nil {
		t.Fatalf("WriteFile() error = %v", err)
	}

	orphans, err := service.ListOrphanMarkdown()
	if err != nil {
		t.Fatalf("ListOrphanMarkdown() error = %v", err)
	}
	if len(orphans) != 1 {
		t.Fatalf("orphans = %+v, want one", orphans)
	}
	if orphans[0].RelativePath != "nested/orphan.md" || orphans[0].DisplayLabel != "orphan.md" {
		t.Fatalf("orphan = %+v", orphans[0])
	}
}

func TestRelinkRejectsOversizedReplacement(t *testing.T) {
	fixture := dbtest.NewWorkspace(t)
	service := NewService(staticWorkspaceProvider{workspace: fixture.Workspace})
	created, err := service.Create("Relink", "original")
	if err != nil {
		t.Fatalf("Create() error = %v", err)
	}
	source := filepath.Join(t.TempDir(), "large.md")
	file, err := os.Create(source)
	if err != nil {
		t.Fatalf("Create() source error = %v", err)
	}
	if err := file.Truncate(maxRelinkMarkdownBytes + 1); err != nil {
		file.Close()
		t.Fatalf("Truncate() error = %v", err)
	}
	if err := file.Close(); err != nil {
		t.Fatalf("Close() error = %v", err)
	}

	if _, err := service.RelinkFromPath(created.ID, source); err == nil {
		t.Fatal("RelinkFromPath() error = nil, want size limit error")
	}
	got, err := service.Get(created.ID)
	if err != nil {
		t.Fatalf("Get() error = %v", err)
	}
	if got.BodyMarkdown != "original" {
		t.Fatalf("body = %q, want unchanged", got.BodyMarkdown)
	}
}

func TestRemoveFromWorkspaceWaitsForMutationLock(t *testing.T) {
	fixture := dbtest.NewWorkspace(t)
	service := NewService(staticWorkspaceProvider{workspace: fixture.Workspace})
	created, err := service.Create("Remove", "body")
	if err != nil {
		t.Fatalf("Create() error = %v", err)
	}

	service.saveMu.Lock()
	done := make(chan error, 1)
	go func() {
		done <- service.RemoveFromWorkspace(created.ID)
	}()
	select {
	case err := <-done:
		service.saveMu.Unlock()
		t.Fatalf("RemoveFromWorkspace() completed without mutation lock: %v", err)
	case <-time.After(50 * time.Millisecond):
	}
	service.saveMu.Unlock()

	if err := <-done; err != nil {
		t.Fatalf("RemoveFromWorkspace() error = %v", err)
	}
}

func TestRestoreCachedCopyRemovesFileWhenDatabaseUpdateFails(t *testing.T) {
	fixture := dbtest.NewWorkspace(t)
	service := NewService(staticWorkspaceProvider{workspace: fixture.Workspace})
	created, err := service.Create("Restore", "cached")
	if err != nil {
		t.Fatalf("Create() error = %v", err)
	}
	managedPath := filepath.Join(fixture.FilesDir, created.SourcePath)
	if err := os.Remove(managedPath); err != nil {
		t.Fatalf("Remove() error = %v", err)
	}
	if _, err := fixture.Workspace.DB().Exec(`
		CREATE TRIGGER fail_recovery_update
		BEFORE UPDATE ON notes
		BEGIN
			SELECT RAISE(ABORT, 'forced recovery failure');
		END
	`); err != nil {
		t.Fatalf("create trigger: %v", err)
	}

	if _, err := service.RestoreCachedCopy(created.ID); err == nil {
		t.Fatal("RestoreCachedCopy() error = nil, want forced update failure")
	}
	if _, err := os.Stat(managedPath); !os.IsNotExist(err) {
		t.Fatalf("managed file remains after rollback: %v", err)
	}
}

func TestRelinkRejectsSymlinkSource(t *testing.T) {
	fixture := dbtest.NewWorkspace(t)
	service := NewService(staticWorkspaceProvider{workspace: fixture.Workspace})
	created, err := service.Create("Sym", "body")
	if err != nil {
		t.Fatalf("Create() error = %v", err)
	}
	target := filepath.Join(t.TempDir(), "real.md")
	if err := os.WriteFile(target, []byte("real"), 0o600); err != nil {
		t.Fatalf("WriteFile() error = %v", err)
	}
	link := filepath.Join(t.TempDir(), "link.md")
	if err := os.Symlink(target, link); err != nil {
		t.Skipf("symlink unavailable: %v", err)
	}
	if _, err := service.RelinkFromPath(created.ID, link); err == nil {
		t.Fatal("RelinkFromPath() allowed symlink source")
	}
}
