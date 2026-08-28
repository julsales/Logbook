package ingest

import (
	"errors"
	"fmt"
	"io"
	"io/fs"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"logbook/internal/notes"
	"logbook/internal/testing/dbtest"
)

func TestExtractPDFTextLiteralsSupportsHexStrings(t *testing.T) {
	got, err := extractPDFTextLiterals([]byte("(Hello) Tj <20576f726c64> Tj"))
	if err != nil {
		t.Fatalf("extractPDFTextLiterals() error = %v", err)
	}
	if got != "Hello  World" {
		t.Fatalf("text = %q, want %q", got, "Hello  World")
	}
}

type failingReader struct{}

func (failingReader) Read([]byte) (int, error) {
	return 0, errors.New("decompression failed")
}

func TestReadPDFPageContentPropagatesReadError(t *testing.T) {
	if _, err := readPDFPageContent(failingReader{}); err == nil || !strings.Contains(err.Error(), "decompression failed") {
		t.Fatalf("readPDFPageContent() error = %v", err)
	}
}

func TestReadPDFPageContentRejectsOversizedPage(t *testing.T) {
	r := strings.NewReader(strings.Repeat("A", int(MaxPDFPageBytes)+1))
	_, err := readPDFPageContent(r)
	if err == nil {
		t.Fatal("readPDFPageContent() error = nil, want page byte-limit rejection")
	}
	if !strings.Contains(err.Error(), "byte limit") {
		t.Fatalf("readPDFPageContent() error = %v, want byte limit", err)
	}
}

func TestExtractPDFTextRejectsOversizedFile(t *testing.T) {
	path := filepath.Join(t.TempDir(), "huge.pdf")
	f, err := os.Create(path)
	if err != nil {
		t.Fatalf("Create() error = %v", err)
	}
	if err := f.Truncate(MaxPDFFileBytes + 1); err != nil {
		t.Fatalf("Truncate() error = %v", err)
	}
	if err := f.Close(); err != nil {
		t.Fatalf("Close() error = %v", err)
	}

	_, err = ExtractPDFText(path)
	if err == nil {
		t.Fatal("ExtractPDFText() error = nil, want file byte-limit rejection")
	}
	if !strings.Contains(err.Error(), "byte limit") {
		t.Fatalf("ExtractPDFText() error = %v, want byte limit", err)
	}
}

func TestCopyManagedPDFDoesNotReplaceAfterCreateIOError(t *testing.T) {
	createErr := errors.New("disk full")
	replaced := false
	source := filepath.Join(t.TempDir(), "source.pdf")
	if err := os.WriteFile(source, []byte("pdf"), 0o600); err != nil {
		t.Fatalf("WriteFile() error = %v", err)
	}
	err := copyManagedPDF(source, "managed.pdf",
		func(string, io.Reader, fs.FileMode) error { return createErr },
		func(string, io.Reader, fs.FileMode) error {
			replaced = true
			return nil
		},
	)
	if !errors.Is(err, createErr) {
		t.Fatalf("copyManagedPDF() error = %v, want %v", err, createErr)
	}
	if replaced {
		t.Fatal("replacement attempted after non-ErrExist create failure")
	}
}

func TestImportPDFImportsTextAndReplacesManagedCopy(t *testing.T) {
	fixture := dbtest.NewWorkspace(t)
	service := NewService(notes.NewService(staticWorkspaceProvider{workspace: fixture.Workspace}), staticWorkspaceProvider{workspace: fixture.Workspace})
	source := filepath.Join(t.TempDir(), "chapter.pdf")
	writeTestPDF(t, source, "q Q")
	version := "First version"
	service.pdfTextExtractor = func(string) (string, error) { return version, nil }

	first, err := service.ImportPDF(source)
	if err != nil {
		t.Fatalf("ImportPDF() first error = %v", err)
	}
	if !strings.Contains(first.BodyMarkdown, "First version") {
		t.Fatalf("first body = %q", first.BodyMarkdown)
	}

	version = "Second version"
	second, err := service.ImportPDF(source)
	if err != nil {
		t.Fatalf("ImportPDF() second error = %v", err)
	}
	if !strings.Contains(second.BodyMarkdown, "Second version") {
		t.Fatalf("second body = %q", second.BodyMarkdown)
	}
}

func TestImportPDFRejectsImageOnlyDocument(t *testing.T) {
	fixture := dbtest.NewWorkspace(t)
	service := NewService(notes.NewService(staticWorkspaceProvider{workspace: fixture.Workspace}), staticWorkspaceProvider{workspace: fixture.Workspace})
	source := filepath.Join(t.TempDir(), "scan.pdf")
	writeTestPDF(t, source, "q Q")
	service.pdfTextExtractor = func(string) (string, error) { return "", nil }

	_, err := service.ImportPDF(source)
	if !errors.Is(err, ErrUnsupportedWithoutOCR) {
		t.Fatalf("ImportPDF() error = %v, want ErrUnsupportedWithoutOCR", err)
	}
}

func writeTestPDF(t *testing.T, path, content string) {
	t.Helper()
	objects := []string{
		"1 0 obj<< /Type /Catalog /Pages 2 0 R >>endobj\n",
		"2 0 obj<< /Type /Pages /Kids [3 0 R] /Count 1 >>endobj\n",
		"3 0 obj<< /Type /Page /Parent 2 0 R /MediaBox [0 0 612 792] /Contents 4 0 R /Resources<< /Font<< /F1 5 0 R >> >> >>endobj\n",
		fmt.Sprintf("4 0 obj<< /Length %d >>stream\n%s\nendstream endobj\n", len(content), content),
		"5 0 obj<< /Type /Font /Subtype /Type1 /BaseFont /Helvetica >>endobj\n",
	}
	var pdf strings.Builder
	pdf.WriteString("%PDF-1.4\n")
	offsets := make([]int, len(objects)+1)
	for i, object := range objects {
		offsets[i+1] = pdf.Len()
		pdf.WriteString(object)
	}
	xref := pdf.Len()
	fmt.Fprintf(&pdf, "xref\n0 %d\n0000000000 65535 f \n", len(objects)+1)
	for i := 1; i <= len(objects); i++ {
		fmt.Fprintf(&pdf, "%010d 00000 n \n", offsets[i])
	}
	fmt.Fprintf(&pdf, "trailer<< /Size %d /Root 1 0 R >>\nstartxref\n%d\n%%%%EOF\n", len(objects)+1, xref)
	if err := os.WriteFile(path, []byte(pdf.String()), 0o600); err != nil {
		t.Fatalf("WriteFile() error = %v", err)
	}
}
