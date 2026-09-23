package sourcedocs

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"log/slog"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"logbook/internal/ingest"
	"logbook/internal/platform"
	"logbook/internal/testing/dbtest"
	"logbook/internal/workspace"
)

type staticWorkspaceProvider struct {
	workspace *workspace.Workspace
}

func (p staticWorkspaceProvider) Current() (*workspace.Workspace, error) {
	return p.workspace, nil
}

func newTestService(t *testing.T, fixture *dbtest.WorkspaceFixture) *Service {
	t.Helper()
	service := NewService(staticWorkspaceProvider{workspace: fixture.Workspace}, nil)
	service.extractText = func([]byte) (string, error) {
		return "Extracted PDF knowledge base text.", nil
	}
	return service
}

func writeTestPDF(t *testing.T, path string, content []byte) {
	t.Helper()
	if err := os.WriteFile(path, content, 0o600); err != nil {
		t.Fatalf("WriteFile() error = %v", err)
	}
}

func TestImportRetryAfterDatabaseFailure(t *testing.T) {
	fixture := dbtest.NewWorkspace(t)
	service := newTestService(t, fixture)
	source := filepath.Join(t.TempDir(), "retry.pdf")
	writeTestPDF(t, source, []byte("%PDF-1.4 original"))
	if _, err := fixture.DB().Exec(`CREATE TRIGGER reject_source BEFORE INSERT ON ai_source_documents BEGIN SELECT RAISE(FAIL, 'injected failure'); END`); err != nil {
		t.Fatal(err)
	}
	if _, err := service.Import(source); err == nil {
		t.Fatal("wanted insert failure")
	}
	if _, err := fixture.DB().Exec(`DROP TRIGGER reject_source`); err != nil {
		t.Fatal(err)
	}
	if _, err := service.Import(source); err != nil {
		t.Fatalf("retry blocked by failed attempt: %v", err)
	}
}

func TestImportSnapshotSurvivesSourceReplacement(t *testing.T) {
	fixture := dbtest.NewWorkspace(t)
	service := newTestService(t, fixture)
	source := filepath.Join(t.TempDir(), "replace.pdf")
	original := []byte("%PDF-1.4 approved original")
	writeTestPDF(t, source, original)
	service.extractText = func(payload []byte) (string, error) {
		if !bytes.Equal(payload, original) {
			t.Fatal("extractor did not receive approved snapshot")
		}
		replacement := filepath.Join(filepath.Dir(source), "replacement.pdf")
		writeTestPDF(t, replacement, []byte("%PDF-1.4 unapproved replacement"))
		if err := os.Rename(replacement, source); err != nil {
			t.Fatal(err)
		}
		return "original text", nil
	}
	doc, err := service.Import(source)
	if err != nil {
		t.Fatal(err)
	}
	stored, err := os.ReadFile(filepath.Join(fixture.FilesDir, filepath.FromSlash(doc.RelPath)))
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.Equal(stored, original) {
		t.Fatal("stored PDF differs from hashed and extracted source")
	}
}

func TestImportCleansAttemptOnWriteFailure(t *testing.T) {
	for _, afterPublish := range []bool{false, true} {
		t.Run(fmt.Sprint(afterPublish), func(t *testing.T) {
			fixture := dbtest.NewWorkspace(t)
			service := newTestService(t, fixture)
			source := filepath.Join(t.TempDir(), "retry.pdf")
			writeTestPDF(t, source, []byte("%PDF-1.4 original"))
			var attempt string
			service.writeFile = func(path string, data []byte, mode os.FileMode) error {
				attempt = filepath.Dir(path)
				if strings.HasSuffix(path, ".txt") {
					if afterPublish {
						if err := platform.AtomicCreate(path, data, mode); err != nil {
							return err
						}
					}
					return errors.New("injected sidecar failure")
				}
				return platform.AtomicCreate(path, data, mode)
			}
			if _, err := service.Import(source); err == nil {
				t.Fatal("expected sidecar failure")
			}
			if _, err := os.Stat(attempt); !errors.Is(err, os.ErrNotExist) {
				t.Fatalf("failed attempt remains: %v", err)
			}
			service.writeFile = platform.AtomicCreate
			if _, err := service.Import(source); err != nil {
				t.Fatalf("retry: %v", err)
			}
		})
	}
}

func TestImportDoesNotDeletePreexistingOrphans(t *testing.T) {
	fixture := dbtest.NewWorkspace(t)
	service := newTestService(t, fixture)
	payload := []byte("%PDF-1.4 original")
	source := filepath.Join(t.TempDir(), "retry.pdf")
	writeTestPDF(t, source, payload)
	digest := sha256.Sum256(payload)
	old := filepath.Join(fixture.FilesDir, "kb", "pdf", hex.EncodeToString(digest[:]), "retry.pdf")
	if err := os.MkdirAll(filepath.Dir(old), 0700); err != nil {
		t.Fatal(err)
	}
	writeTestPDF(t, old, []byte("preexisting orphan - do not overwrite"))
	if _, err := service.Import(source); err != nil {
		t.Fatal(err)
	}
	content, err := os.ReadFile(old)
	if err != nil || string(content) != "preexisting orphan - do not overwrite" {
		t.Fatalf("preexisting file changed: %v", err)
	}
}

func TestApprovedPDFRejectsReplacementAndMutation(t *testing.T) {
	for _, replace := range []bool{false, true} {
		t.Run(fmt.Sprint(replace), func(t *testing.T) {
			fixture := dbtest.NewWorkspace(t)
			service := newTestService(t, fixture)
			source := filepath.Join(t.TempDir(), "approved.pdf")
			writeTestPDF(t, source, []byte("%PDF-1.4 original"))
			approval, err := ApprovePDF(source)
			if err != nil {
				t.Fatal(err)
			}
			if replace {
				other := filepath.Join(filepath.Dir(source), "other.pdf")
				writeTestPDF(t, other, []byte("%PDF-1.4 replaced"))
				if err := os.Rename(other, source); err != nil {
					t.Fatal(err)
				}
			} else {
				writeTestPDF(t, source, []byte("%PDF-1.4 modified in place and larger"))
			}
			service.extractText = func([]byte) (string, error) { t.Error("unapproved source reached extractor"); return "", nil }
			if _, err := service.ImportApproved(context.Background(), approval); !errors.Is(err, ErrSourceChanged) {
				t.Fatalf("got %v", err)
			}
		})
	}
}

func TestApprovedPDFRejectsContentChangeWithPreservedMetadata(t *testing.T) {
	fixture := dbtest.NewWorkspace(t)
	service := newTestService(t, fixture)
	path := filepath.Join(t.TempDir(), "approved.pdf")
	original := []byte("%PDF-1.4 original")
	altered := []byte("%PDF-1.4 tampered")
	if len(original) != len(altered) {
		t.Fatal("fixture lengths differ")
	}
	writeTestPDF(t, path, original)
	approved, err := ApprovePDF(path)
	if err != nil {
		t.Fatal(err)
	}
	before, err := os.Stat(path)
	if err != nil {
		t.Fatal(err)
	}
	writeTestPDF(t, path, altered)
	if err := os.Chtimes(path, before.ModTime(), before.ModTime()); err != nil {
		t.Fatal(err)
	}
	after, err := os.Stat(path)
	if err != nil {
		t.Fatal(err)
	}
	if !sameSource(before, after) {
		t.Fatal("fixture did not preserve identity, size and mtime")
	}
	called := false
	service.extractText = func([]byte) (string, error) { called = true; return "tampered text", nil }
	if _, err := service.ImportApproved(context.Background(), approved); !errors.Is(err, ErrSourceChanged) {
		t.Errorf("ImportApproved() error = %v, want ErrSourceChanged", err)
	}
	if called {
		t.Error("changed content reached the extractor")
	}
	var count int
	if err := fixture.DB().QueryRow(`SELECT COUNT(*) FROM ai_source_documents`).Scan(&count); err != nil {
		t.Fatal(err)
	}
	if count != 0 {
		t.Error("changed content was persisted")
	}
	if _, err := os.Stat(filepath.Join(fixture.FilesDir, "kb")); !errors.Is(err, os.ErrNotExist) {
		t.Errorf("changed content created managed storage: %v", err)
	}

	// Restoring the approved bytes permits the original approval to be used.
	writeTestPDF(t, path, original)
	if err := os.Chtimes(path, before.ModTime(), before.ModTime()); err != nil {
		t.Fatal(err)
	}
	service.extractText = func(payload []byte) (string, error) {
		if !bytes.Equal(payload, original) {
			t.Error("wrong approved payload")
		}
		return "original text", nil
	}
	if _, err := service.ImportApproved(context.Background(), approved); err != nil {
		t.Fatalf("restored approved content rejected: %v", err)
	}
}

func TestImportCancellationBeforePublication(t *testing.T) {
	fixture := dbtest.NewWorkspace(t)
	service := newTestService(t, fixture)
	source := filepath.Join(t.TempDir(), "cancel.pdf")
	writeTestPDF(t, source, []byte("%PDF-1.4 original"))
	approved, err := ApprovePDF(source)
	if err != nil {
		t.Fatal(err)
	}
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	service.extractText = func([]byte) (string, error) { cancel(); return "private text", nil }
	if _, err := service.ImportApproved(ctx, approved); !errors.Is(err, context.Canceled) {
		t.Fatalf("got %v", err)
	}
	var count int
	if err := fixture.DB().QueryRow(`SELECT COUNT(*) FROM ai_source_documents`).Scan(&count); err != nil {
		t.Fatal(err)
	}
	if count != 0 {
		t.Fatal("canceled import persisted")
	}
}

func TestImportCreatesSourceDocumentWithoutNotesRow(t *testing.T) {
	fixture := dbtest.NewWorkspace(t)
	service := newTestService(t, fixture)

	var notesBefore int
	if err := fixture.DB().QueryRow(`SELECT COUNT(*) FROM notes`).Scan(&notesBefore); err != nil {
		t.Fatalf("notes count before error = %v", err)
	}

	source := filepath.Join(t.TempDir(), "reference.pdf")
	pdfBytes := []byte("%PDF-1.4 reference document bytes")
	writeTestPDF(t, source, pdfBytes)

	doc, err := service.Import(source)
	if err != nil {
		t.Fatalf("Import() error = %v", err)
	}
	if doc.ID == 0 {
		t.Fatal("doc.ID = 0, want non-zero")
	}
	if doc.Title != "Reference" {
		t.Fatalf("doc.Title = %q, want %q", doc.Title, "Reference")
	}
	if doc.RelPath == "" {
		t.Fatal("doc.RelPath = empty, want managed relative path")
	}

	wantHash := sha256.Sum256(pdfBytes)
	if doc.ContentHash != hex.EncodeToString(wantHash[:]) {
		t.Fatalf("doc.ContentHash = %q, want %q", doc.ContentHash, hex.EncodeToString(wantHash[:]))
	}

	var docsCount int
	if err := fixture.DB().QueryRow(`SELECT COUNT(*) FROM ai_source_documents`).Scan(&docsCount); err != nil {
		t.Fatalf("ai_source_documents count error = %v", err)
	}
	if docsCount != 1 {
		t.Fatalf("ai_source_documents count = %d, want 1", docsCount)
	}

	var notesAfter int
	if err := fixture.DB().QueryRow(`SELECT COUNT(*) FROM notes`).Scan(&notesAfter); err != nil {
		t.Fatalf("notes count after error = %v", err)
	}
	if notesAfter != notesBefore {
		t.Fatalf("notes count changed from %d to %d", notesBefore, notesAfter)
	}

	managedPDF := filepath.Join(fixture.FilesDir, filepath.FromSlash(doc.RelPath))
	if _, err := os.Stat(managedPDF); err != nil {
		t.Fatalf("managed PDF missing at %q: %v", managedPDF, err)
	}
}

func TestImportRejectsPathTraversal(t *testing.T) {
	fixture := dbtest.NewWorkspace(t)
	service := newTestService(t, fixture)

	root := t.TempDir()
	realFile := filepath.Join(root, "reference.pdf")
	writeTestPDF(t, realFile, []byte("%PDF-1.4 real"))

	traversalPath := root + "/sub/../../" + filepath.Base(root) + "/reference.pdf"
	if _, err := service.Import(traversalPath); err == nil {
		t.Fatal("Import() error = nil, want path traversal rejection")
	}

	var docsCount int
	if err := fixture.DB().QueryRow(`SELECT COUNT(*) FROM ai_source_documents`).Scan(&docsCount); err != nil {
		t.Fatalf("ai_source_documents count error = %v", err)
	}
	if docsCount != 0 {
		t.Fatalf("ai_source_documents count = %d, want 0", docsCount)
	}
}

func TestImportRejectsSymlinkEscape(t *testing.T) {
	fixture := dbtest.NewWorkspace(t)
	service := newTestService(t, fixture)

	root := t.TempDir()
	outside := filepath.Join(t.TempDir(), "outside.pdf")
	writeTestPDF(t, outside, []byte("%PDF-1.4 outside"))

	symlinkPath := filepath.Join(root, "escaped.pdf")
	if err := os.Symlink(outside, symlinkPath); err != nil {
		t.Skip("symlink not supported on this platform")
	}

	if _, err := service.Import(symlinkPath); err == nil {
		t.Fatal("Import() error = nil, want symlink escape rejection")
	}

	var docsCount int
	if err := fixture.DB().QueryRow(`SELECT COUNT(*) FROM ai_source_documents`).Scan(&docsCount); err != nil {
		t.Fatalf("ai_source_documents count error = %v", err)
	}
	if docsCount != 0 {
		t.Fatalf("ai_source_documents count = %d, want 0", docsCount)
	}
}

func TestImportRejectsOversizedPDF(t *testing.T) {
	fixture := dbtest.NewWorkspace(t)
	service := newTestService(t, fixture)

	path := filepath.Join(t.TempDir(), "huge.pdf")
	f, err := os.Create(path)
	if err != nil {
		t.Fatalf("Create() error = %v", err)
	}
	if err := f.Truncate(ingest.MaxPDFFileBytes + 1); err != nil {
		t.Fatalf("Truncate() error = %v", err)
	}
	if err := f.Close(); err != nil {
		t.Fatalf("Close() error = %v", err)
	}

	if _, err := service.Import(path); err == nil {
		t.Fatal("Import() error = nil, want oversized PDF rejection")
	} else if !strings.Contains(err.Error(), "byte limit") {
		t.Fatalf("Import() error = %v, want byte limit", err)
	}

	var docsCount int
	if err := fixture.DB().QueryRow(`SELECT COUNT(*) FROM ai_source_documents`).Scan(&docsCount); err != nil {
		t.Fatalf("ai_source_documents count error = %v", err)
	}
	if docsCount != 0 {
		t.Fatalf("ai_source_documents count = %d, want 0", docsCount)
	}
}

func TestTextReturnsExtractedContent(t *testing.T) {
	fixture := dbtest.NewWorkspace(t)
	service := newTestService(t, fixture)
	const plantedText = "SECRET_KB_EXTRACTED_TEXT_for_ai_context_xyz"

	service.extractText = func([]byte) (string, error) {
		return plantedText, nil
	}

	source := filepath.Join(t.TempDir(), "kb-source.pdf")
	writeTestPDF(t, source, []byte("%PDF-1.4 kb text getter"))

	doc, err := service.Import(source)
	if err != nil {
		t.Fatalf("Import() error = %v", err)
	}

	got, err := service.Text(context.Background(), doc.ID)
	if err != nil {
		t.Fatalf("Text() error = %v", err)
	}
	if got != plantedText {
		t.Fatalf("Text() = %q, want %q", got, plantedText)
	}
}

func TestSourceDocs_logsOmitExtractedText(t *testing.T) {
	const plantedText = "SECRET_KB_EXTRACTED_TEXT_logging_check_xyz"

	fixture := dbtest.NewWorkspace(t)
	var buf bytes.Buffer
	logger := slog.New(slog.NewJSONHandler(&buf, nil))
	service := NewService(staticWorkspaceProvider{workspace: fixture.Workspace}, logger)
	service.extractText = func([]byte) (string, error) {
		return plantedText, nil
	}

	source := filepath.Join(t.TempDir(), "kb-source.pdf")
	writeTestPDF(t, source, []byte("%PDF-1.4 kb logging"))

	doc, err := service.Import(source)
	if err != nil {
		t.Fatalf("Import() error = %v", err)
	}
	if _, err := service.Text(context.Background(), doc.ID); err != nil {
		t.Fatalf("Text() error = %v", err)
	}

	out := buf.String()
	if strings.Contains(out, plantedText) {
		t.Fatalf("log leaked extracted text: %s", out)
	}
	if !strings.Contains(out, doc.RelPath) {
		t.Fatalf("log should include rel_path for observability: %s", out)
	}
}

func TestTextRejectsTraversalRelPath(t *testing.T) {
	fixture := dbtest.NewWorkspace(t)
	service := newTestService(t, fixture)

	result, err := fixture.DB().Exec(
		`INSERT INTO ai_source_documents (title, rel_path, content_hash) VALUES (?, ?, ?)`,
		"Evil", "../../secret.txt", "deadbeef",
	)
	if err != nil {
		t.Fatalf("insert error = %v", err)
	}
	id, err := result.LastInsertId()
	if err != nil {
		t.Fatalf("LastInsertId() error = %v", err)
	}

	if _, err := service.Text(context.Background(), id); err == nil {
		t.Fatal("Text() error = nil, want traversal rejection")
	}
}

func TestTextRejectsSidecarSymlink(t *testing.T) {
	fixture := dbtest.NewWorkspace(t)
	service := newTestService(t, fixture)

	outside := filepath.Join(t.TempDir(), "secret.txt")
	if err := os.WriteFile(outside, []byte("secret"), 0o600); err != nil {
		t.Fatalf("WriteFile() error = %v", err)
	}

	result, err := fixture.DB().Exec(
		`INSERT INTO ai_source_documents (title, rel_path, content_hash) VALUES (?, ?, ?)`,
		"Linked", "kb/pdf/abcd/doc.pdf", "deadbeef",
	)
	if err != nil {
		t.Fatalf("insert error = %v", err)
	}
	id, err := result.LastInsertId()
	if err != nil {
		t.Fatalf("LastInsertId() error = %v", err)
	}

	sidecar := filepath.Join(fixture.FilesDir, "kb", "pdf", "abcd", "doc.pdf.txt")
	if err := os.MkdirAll(filepath.Dir(sidecar), 0o700); err != nil {
		t.Fatalf("MkdirAll() error = %v", err)
	}
	if err := os.Symlink(outside, sidecar); err != nil {
		t.Skip("symlink not supported on this platform")
	}

	if _, err := service.Text(context.Background(), id); err == nil {
		t.Fatal("Text() error = nil, want sidecar symlink rejection")
	}
}

func TestHashFileRejectsSymlink(t *testing.T) {
	dir := t.TempDir()
	real := filepath.Join(dir, "real.pdf")
	writeTestPDF(t, real, []byte("%PDF-1.4 real"))
	link := filepath.Join(dir, "escaped.pdf")
	if err := os.Symlink(real, link); err != nil {
		t.Skip("symlink not supported on this platform")
	}

	if _, err := hashFile(link); err == nil {
		t.Fatal("hashFile() error = nil, want symlink rejection")
	}
}

func TestCopyManagedFileRejectsSymlink(t *testing.T) {
	dir := t.TempDir()
	real := filepath.Join(dir, "real.pdf")
	writeTestPDF(t, real, []byte("%PDF-1.4 real"))
	link := filepath.Join(dir, "escaped.pdf")
	if err := os.Symlink(real, link); err != nil {
		t.Skip("symlink not supported on this platform")
	}

	if err := copyManagedFile(link, filepath.Join(dir, "managed.pdf")); err == nil {
		t.Fatal("copyManagedFile() error = nil, want symlink rejection")
	}
}

func TestRemoveDeletesRowAndManagedFiles(t *testing.T) {
	fixture := dbtest.NewWorkspace(t)
	service := newTestService(t, fixture)

	source := filepath.Join(t.TempDir(), "reference.pdf")
	writeTestPDF(t, source, []byte("%PDF-1.4 reference document bytes"))

	doc, err := service.Import(source)
	if err != nil {
		t.Fatalf("Import() error = %v", err)
	}
	managedPDF := filepath.Join(fixture.FilesDir, filepath.FromSlash(doc.RelPath))
	sidecar := managedPDF + ".txt"

	if err := service.Remove(doc.ID); err != nil {
		t.Fatalf("Remove() error = %v", err)
	}

	var docsCount int
	if err := fixture.DB().QueryRow(`SELECT COUNT(*) FROM ai_source_documents`).Scan(&docsCount); err != nil {
		t.Fatalf("ai_source_documents count error = %v", err)
	}
	if docsCount != 0 {
		t.Fatalf("ai_source_documents count = %d, want 0", docsCount)
	}
	if _, err := os.Stat(managedPDF); !os.IsNotExist(err) {
		t.Fatalf("managed PDF still exists at %q: %v", managedPDF, err)
	}
	if _, err := os.Stat(sidecar); !os.IsNotExist(err) {
		t.Fatalf("sidecar still exists at %q: %v", sidecar, err)
	}

	if _, err := service.Import(source); err != nil {
		t.Fatalf("Import() after Remove error = %v", err)
	}
}
