package sourcedocs

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"logbook/internal/testing/dbtest"
)

func TestRepositoryRejectsDuplicateRelPath(t *testing.T) {
	fixture := dbtest.NewWorkspace(t)
	repo := newRepository(fixture.DB())

	if _, err := repo.insert("First", "kb/pdf/abc/reference.pdf", "hash-one"); err != nil {
		t.Fatalf("first insert error = %v", err)
	}
	if _, err := repo.insert("Second", "kb/pdf/abc/reference.pdf", "hash-two"); err == nil {
		t.Fatal("second insert error = nil, want unique rel_path rejection")
	} else if !strings.Contains(err.Error(), "UNIQUE") && !strings.Contains(strings.ToLower(err.Error()), "unique") {
		t.Fatalf("second insert error = %v, want unique constraint failure", err)
	}
}

func TestImportRejectsDuplicateRelPath(t *testing.T) {
	fixture := dbtest.NewWorkspace(t)
	service := newTestService(t, fixture)

	dir := t.TempDir()
	first := filepath.Join(dir, "reference.pdf")
	secondDir := filepath.Join(dir, "copy")
	if err := os.MkdirAll(secondDir, 0o755); err != nil {
		t.Fatalf("MkdirAll() error = %v", err)
	}
	second := filepath.Join(secondDir, "reference.pdf")
	pdfBytes := []byte("%PDF-1.4 same content for duplicate path test")
	writeTestPDF(t, first, pdfBytes)
	writeTestPDF(t, second, pdfBytes)

	if _, err := service.Import(first); err != nil {
		t.Fatalf("first Import() error = %v", err)
	}
	if _, err := service.Import(second); err == nil {
		t.Fatal("second Import() error = nil, want duplicate rel_path rejection")
	}
}
