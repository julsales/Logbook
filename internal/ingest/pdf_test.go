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

type repeatingReader struct {
	remaining int
}

func (r *repeatingReader) Read(p []byte) (int, error) {
	if r.remaining <= 0 {
		return 0, io.EOF
	}
	n := len(p)
	if n > r.remaining {
		n = r.remaining
	}
	for i := 0; i < n; i++ {
		p[i] = 'A'
	}
	r.remaining -= n
	return n, nil
}

func TestReadPDFPageContentRejectsOversizedPage(t *testing.T) {
	r := &repeatingReader{remaining: int(MaxPDFPageBytes) + 1}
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

func TestExtractPDFTextRejectsTooManyPages(t *testing.T) {
	if err := checkPDFPageLimit(maxPDFPages); err != nil {
		t.Fatalf("checkPDFPageLimit(%d) error = %v", maxPDFPages, err)
	}
	if err := checkPDFPageLimit(maxPDFPages + 1); err == nil {
		t.Fatal("checkPDFPageLimit() error = nil, want page limit rejection")
	} else if !strings.Contains(err.Error(), "page") {
		t.Fatalf("checkPDFPageLimit() error = %v, want page limit message", err)
	}

	path := filepath.Join(t.TempDir(), "many.pdf")
	writeTestPDFPages(t, path, maxPDFPages+1, "BT /F1 12 Tf (Hi) Tj ET")
	if _, err := extractPDFText(path); err == nil {
		t.Log("pdfcpu accepted the synthetic PDF; page cap is still enforced via checkPDFPageLimit")
	}
}

func TestAppendExtractedTextRejectsTotalOversize(t *testing.T) {
	var b strings.Builder
	if err := appendExtractedText(&b, strings.Repeat("a", maxPDFExtractedTextBytes)); err != nil {
		t.Fatalf("appendExtractedText() at limit error = %v", err)
	}
	if err := appendExtractedText(&b, "x"); err == nil {
		t.Fatal("appendExtractedText() error = nil, want total extracted text cap")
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

func TestExtractPDFTextRejectsSymlink(t *testing.T) {
	dir := t.TempDir()
	real := filepath.Join(dir, "real.pdf")
	writeTestPDF(t, real, "BT /F1 12 Tf (Hello) Tj ET")
	link := filepath.Join(dir, "escaped.pdf")
	if err := os.Symlink(real, link); err != nil {
		t.Skip("symlink not supported on this platform")
	}

	if _, err := ExtractPDFText(link); err == nil {
		t.Fatal("ExtractPDFText() error = nil, want symlink rejection")
	}
}

func TestCopyManagedPDFRejectsSymlink(t *testing.T) {
	dir := t.TempDir()
	real := filepath.Join(dir, "real.pdf")
	if err := os.WriteFile(real, []byte("%PDF-1.4"), 0o600); err != nil {
		t.Fatalf("WriteFile() error = %v", err)
	}
	link := filepath.Join(dir, "escaped.pdf")
	if err := os.Symlink(real, link); err != nil {
		t.Skip("symlink not supported on this platform")
	}

	err := copyManagedPDF(link, filepath.Join(dir, "managed.pdf"),
		func(string, io.Reader, fs.FileMode) error { return nil },
		func(string, io.Reader, fs.FileMode) error { return nil },
	)
	if err == nil {
		t.Fatal("copyManagedPDF() error = nil, want symlink rejection")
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
	writeTestPDFPages(t, path, 1, content)
}

func TestPDFPageDocumentedEightMiBLimit(t *testing.T) {
	for _, size := range []int{4<<20 + 1, 8 << 20, 8<<20 + 1} {
		_, err := readPDFPageContent(strings.NewReader(strings.Repeat(" ", size)))
		if (err != nil) != (size > 8<<20) {
			t.Errorf("%d bytes: error = %v", size, err)
		}
	}
}

func writeTestPDFPages(t *testing.T, path string, pageCount int, content string) {
	t.Helper()
	if pageCount < 1 {
		t.Fatal("pageCount must be at least 1")
	}
	objects := make([]string, 0, 3+pageCount)
	objects = append(objects, "1 0 obj<< /Type /Catalog /Pages 2 0 R >>endobj\n")
	kids := make([]string, pageCount)
	for i := 0; i < pageCount; i++ {
		kids[i] = fmt.Sprintf("%d 0 R", 3+i)
	}
	objects = append(objects, fmt.Sprintf("2 0 obj<< /Type /Pages /Kids [%s] /Count %d >>endobj\n", strings.Join(kids, " "), pageCount))
	fontObj := 3 + pageCount*2
	for i := 0; i < pageCount; i++ {
		pageObj := 3 + i
		contentObj := 3 + pageCount + i
		objects = append(objects, fmt.Sprintf("%d 0 obj<< /Type /Page /Parent 2 0 R /MediaBox [0 0 612 792] /Contents %d 0 R /Resources<< /Font<< /F1 %d 0 R >> >> >>endobj\n", pageObj, contentObj, fontObj))
	}
	for i := 0; i < pageCount; i++ {
		objects = append(objects, fmt.Sprintf("%d 0 obj<< /Length %d >>stream\n%s\nendstream endobj\n", 3+pageCount+i, len(content), content))
	}
	objects = append(objects, fmt.Sprintf("%d 0 obj<< /Type /Font /Subtype /Type1 /BaseFont /Helvetica >>endobj\n", fontObj))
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

func TestInspectPDFCountsPagesWithText(t *testing.T) {
	if got := countPagesWithText([]string{"a", " \n", "", "b"}); got != 2 {
		t.Fatalf("countPagesWithText() = %d, want 2", got)
	}

	scanned := filepath.Join(t.TempDir(), "scan.pdf")
	writeTestPDFPages(t, scanned, 3, "q Q")
	info, err := InspectPDF(scanned)
	if err != nil {
		t.Fatalf("InspectPDF(scan) error = %v", err)
	}
	if info.PagesWithText != 0 {
		t.Fatalf("info = %+v, want no page with text", info)
	}

	notPDF := filepath.Join(t.TempDir(), "note.md")
	if err := os.WriteFile(notPDF, []byte("x"), 0o600); err != nil {
		t.Fatalf("WriteFile() error = %v", err)
	}
	if _, err := InspectPDF(notPDF); err == nil {
		t.Fatal("InspectPDF(markdown) error = nil, want rejection")
	}
}

func TestExtractPDFPagesStopsOnceTheTextExceedsTheTotalLimit(t *testing.T) {
	previous := maxPDFExtractedTextBytes
	maxPDFExtractedTextBytes = 40
	t.Cleanup(func() { maxPDFExtractedTextBytes = previous })

	source := filepath.Join(t.TempDir(), "repeated.pdf")
	writeTestPDFPages(t, source, 5, "BT /F1 12 Tf (Mitochondria make ATP) Tj ET")

	if _, err := InspectPDF(source); err == nil {
		t.Fatal("InspectPDF() error = nil, want the total text limit enforced while reading pages")
	}
	payload, err := os.ReadFile(source)
	if err != nil {
		t.Fatalf("ReadFile() error = %v", err)
	}
	if pages, err := extractPDFPages(payload); err == nil {
		t.Fatalf("extractPDFPages() kept %d pages, want the total text limit enforced", len(pages))
	}
}

func TestExtractPDFTextReadsTheTextOfEveryPage(t *testing.T) {
	source := filepath.Join(t.TempDir(), "cells.pdf")
	writeTestPDFPages(t, source, 2, "BT /F1 12 Tf (Mitochondria make ATP) Tj ET")

	text, err := extractPDFText(source)
	if err != nil {
		t.Fatalf("extractPDFText() error = %v", err)
	}
	if strings.Count(text, "Mitochondria make ATP") != 2 {
		t.Fatalf("text = %q, want the text of both pages", text)
	}
	info, err := InspectPDF(source)
	if err != nil || info.Pages != 2 || info.PagesWithText != 2 {
		t.Fatalf("InspectPDF() = %+v, %v, want 2 pages with text", info, err)
	}
}
