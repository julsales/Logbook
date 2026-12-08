package ingest

import (
	"bytes"
	"encoding/hex"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"os"
	"path/filepath"
	"regexp"
	"strings"

	"github.com/pdfcpu/pdfcpu/pkg/api"
	"github.com/pdfcpu/pdfcpu/pkg/pdfcpu"
	"github.com/pdfcpu/pdfcpu/pkg/pdfcpu/model"

	"logbook/internal/notes"
	"logbook/internal/platform"
)

var ErrUnsupportedWithoutOCR = fmt.Errorf("unsupported_without_ocr")

const (
	MaxPDFFileBytes        int64 = 32 << 20
	MaxPDFPages                  = 200
	MaxPDFPageBytes        int64 = 8 << 20
	maxPDFPages                  = MaxPDFPages
	maxPDFPageContentBytes       = MaxPDFPageBytes
)

// maxPDFExtractedTextBytes bounds the text read from one PDF, counted while
// its pages are read. A variable so tests can lower it.
var maxPDFExtractedTextBytes = 16 << 20

var (
	pdfTextLiteral = regexp.MustCompile(`\((?:\\.|[^\\])*\)`)
	pdfHexLiteral  = regexp.MustCompile(`<([0-9A-Fa-f\s]+)>`)
	pdfTextToken   = regexp.MustCompile(`\((?:\\.|[^\\])*\)|<[0-9A-Fa-f\s]+>`)
)

func (s *Service) ImportPDF(sourcePath string) (notes.Note, error) {
	if _, err := validateImportPath(sourcePath); err != nil {
		return notes.Note{}, err
	}
	if strings.ToLower(filepath.Ext(sourcePath)) != ".pdf" {
		return notes.Note{}, fmt.Errorf("not a PDF file")
	}
	info, err := os.Lstat(sourcePath)
	if err != nil {
		return notes.Note{}, err
	}
	if info.Mode()&os.ModeSymlink != 0 || !info.Mode().IsRegular() {
		return notes.Note{}, fmt.Errorf("PDF source must be a regular file")
	}
	if info.Size() > MaxPDFFileBytes {
		return notes.Note{}, fmt.Errorf("PDF exceeds %d byte limit", MaxPDFFileBytes)
	}
	text, err := s.pdfTextExtractor(sourcePath)
	if err != nil {
		return notes.Note{}, err
	}
	if strings.TrimSpace(text) == "" {
		return notes.Note{}, ErrUnsupportedWithoutOCR
	}

	current, err := s.workspaces.Current()
	if err != nil {
		return notes.Note{}, err
	}
	metadata, err := current.Metadata()
	if err != nil {
		return notes.Note{}, err
	}
	title := deriveTitle(sourcePath)
	managedRel := filepath.ToSlash(filepath.Join("imports", "pdf", filepath.Base(sourcePath)))
	managedAbs := filepath.Join(metadata.FilesPath, filepath.FromSlash(managedRel))
	if err := os.MkdirAll(filepath.Dir(managedAbs), 0o700); err != nil {
		return notes.Note{}, err
	}
	if err := copyManagedPDF(sourcePath, managedAbs, platform.AtomicCreateFromReader, platform.AtomicReplaceFromReader); err != nil {
		return notes.Note{}, fmt.Errorf("copy PDF into managed storage: %w", err)
	}

	body := fmt.Sprintf("# %s\n\n%s\n\n---\n\nSource PDF: `%s`\n", title, strings.TrimSpace(text), managedRel)
	notePath := strings.TrimSuffix(managedRel, filepath.Ext(managedRel)) + ".md"
	note, err := s.notes.CreateImportedWithPath(title, body, "pdf", notePath)
	if err != nil {
		return notes.Note{}, err
	}
	if err := s.recordImport("pdf-file", filepath.Base(sourcePath)); err != nil {
		return notes.Note{}, err
	}
	return note, nil
}

type atomicReaderWrite func(string, io.Reader, fs.FileMode) error

func copyManagedPDF(sourcePath, managedPath string, create, replace atomicReaderWrite) error {
	source, err := platform.OpenRegularNoFollow(sourcePath)
	if err != nil {
		return fmt.Errorf("read PDF source: %w", err)
	}
	createErr := create(managedPath, io.LimitReader(source, MaxPDFFileBytes), 0o600)
	closeErr := source.Close()
	if createErr == nil {
		return closeErr
	}
	if !errors.Is(createErr, fs.ErrExist) {
		return createErr
	}

	source, err = platform.OpenRegularNoFollow(sourcePath)
	if err != nil {
		return fmt.Errorf("reopen PDF source: %w", err)
	}
	defer source.Close()
	return replace(managedPath, io.LimitReader(source, MaxPDFFileBytes), 0o600)
}

func ExtractPDFText(path string) (string, error) {
	payload, err := readPDFPayload(path)
	if err != nil {
		return "", err
	}
	return ExtractPDFTextBytes(payload)
}

// readPDFPayload reads a regular, bounded PDF file without following links.
func readPDFPayload(path string) ([]byte, error) {
	f, err := platform.OpenRegularNoFollow(path)
	if err != nil {
		return nil, err
	}
	defer f.Close()

	info, err := f.Stat()
	if err != nil {
		return nil, err
	}
	if info.Size() > MaxPDFFileBytes {
		return nil, fmt.Errorf("PDF exceeds %d byte limit", MaxPDFFileBytes)
	}

	payload, err := io.ReadAll(io.LimitReader(f, MaxPDFFileBytes+1))
	if err != nil {
		return nil, fmt.Errorf("read PDF: %w", err)
	}
	if int64(len(payload)) > MaxPDFFileBytes {
		return nil, fmt.Errorf("PDF exceeds %d byte limit", MaxPDFFileBytes)
	}
	return payload, nil
}

// ExtractPDFTextBytes parses a bounded snapshot without reopening a mutable path.
func ExtractPDFTextBytes(payload []byte) (string, error) {
	pages, err := extractPDFPages(payload)
	if err != nil {
		return "", err
	}
	var b strings.Builder
	for _, pageText := range pages {
		if pageText != "" {
			if err := appendExtractedText(&b, pageText); err != nil {
				return "", err
			}
			if err := appendExtractedText(&b, " "); err != nil {
				return "", err
			}
		}
		if err := appendExtractedText(&b, "\n\n"); err != nil {
			return "", err
		}
	}
	return strings.TrimSpace(b.String()), nil
}

// extractPDFPages returns the text of each page, empty for a page without
// selectable text. The total text limit is enforced while pages are read, so
// a stream reused by many pages cannot pile up text past it.
func extractPDFPages(payload []byte) ([]string, error) {
	if int64(len(payload)) > MaxPDFFileBytes {
		return nil, fmt.Errorf("PDF exceeds %d byte limit", MaxPDFFileBytes)
	}
	conf := model.NewDefaultConfiguration()
	ctx, err := api.ReadContext(bytes.NewReader(payload), conf)
	if err != nil {
		return nil, fmt.Errorf("read PDF: %w", err)
	}
	// ReadContext leaves PageCount at 0; without this no page is read and the
	// page limit never applies.
	if err := ctx.EnsurePageCount(); err != nil {
		return nil, fmt.Errorf("read PDF page count: %w", err)
	}
	if err := checkPDFPageLimit(ctx.PageCount); err != nil {
		return nil, err
	}
	pages := make([]string, 0, ctx.PageCount)
	total := 0
	for i := 1; i <= ctx.PageCount; i++ {
		r, err := pdfcpu.ExtractPageContent(ctx, i)
		if err != nil {
			return nil, fmt.Errorf("extract PDF page %d: %w", i, err)
		}
		if r == nil {
			if total += pageTextBytes(""); total > maxPDFExtractedTextBytes {
				return nil, errPDFTextTooLarge()
			}
			pages = append(pages, "")
			continue
		}
		raw, err := readPDFPageContent(r)
		if err != nil {
			return nil, fmt.Errorf("read PDF page %d: %w", i, err)
		}
		pageText, err := extractPDFTextLiterals(raw)
		if err != nil {
			return nil, fmt.Errorf("decode PDF page %d text: %w", i, err)
		}
		if total += pageTextBytes(pageText); total > maxPDFExtractedTextBytes {
			return nil, errPDFTextTooLarge()
		}
		pages = append(pages, pageText)
	}
	return pages, nil
}

// PDFInfo says how much of a PDF can be imported as text.
type PDFInfo struct {
	Pages         int `json:"pages"`
	PagesWithText int `json:"pagesWithText"`
}

// InspectPDF counts the pages of a PDF and those with selectable text,
// under the same limits as an import. It changes nothing.
func InspectPDF(path string) (PDFInfo, error) {
	if _, err := validateImportPath(path); err != nil {
		return PDFInfo{}, err
	}
	if strings.ToLower(filepath.Ext(path)) != ".pdf" {
		return PDFInfo{}, fmt.Errorf("not a PDF file")
	}
	payload, err := readPDFPayload(path)
	if err != nil {
		return PDFInfo{}, err
	}
	pages, err := extractPDFPages(payload)
	if err != nil {
		return PDFInfo{}, err
	}
	return PDFInfo{Pages: len(pages), PagesWithText: countPagesWithText(pages)}, nil
}

func countPagesWithText(pages []string) int {
	count := 0
	for _, pageText := range pages {
		if strings.TrimSpace(pageText) != "" {
			count++
		}
	}
	return count
}

func extractPDFText(path string) (string, error) {
	return ExtractPDFText(path)
}

func checkPDFPageLimit(pageCount int) error {
	if pageCount > maxPDFPages {
		return fmt.Errorf("PDF exceeds %d page limit", maxPDFPages)
	}
	return nil
}

// pageTextBytes is what a page adds to the joined text of ExtractPDFTextBytes:
// its text and a space when it has any, then a blank line.
func pageTextBytes(pageText string) int {
	if pageText == "" {
		return 2
	}
	return len(pageText) + 3
}

func errPDFTextTooLarge() error {
	return fmt.Errorf("extracted PDF text exceeds %d byte limit", maxPDFExtractedTextBytes)
}

func appendExtractedText(dst *strings.Builder, pageText string) error {
	if dst.Len()+len(pageText) > maxPDFExtractedTextBytes {
		return errPDFTextTooLarge()
	}
	dst.WriteString(pageText)
	return nil
}

func readPDFPageContent(r io.Reader) ([]byte, error) {
	raw, err := io.ReadAll(io.LimitReader(r, MaxPDFPageBytes+1))
	if err != nil {
		return nil, fmt.Errorf("read page content: %w", err)
	}
	if int64(len(raw)) > MaxPDFPageBytes {
		return nil, fmt.Errorf("PDF page exceeds %d byte limit", MaxPDFPageBytes)
	}
	return raw, nil
}

func extractPDFTextLiterals(raw []byte) (string, error) {
	var b strings.Builder
	for _, token := range pdfTextToken.FindAll(raw, -1) {
		value := string(token)
		if pdfTextLiteral.Match(token) {
			value = value[1 : len(value)-1]
			value = strings.ReplaceAll(value, `\(`, "(")
			value = strings.ReplaceAll(value, `\)`, ")")
			value = strings.ReplaceAll(value, `\n`, "\n")
			value = strings.ReplaceAll(value, `\r`, "")
		} else {
			encoded := strings.Join(strings.Fields(string(pdfHexLiteral.FindSubmatch(token)[1])), "")
			decoded, err := hex.DecodeString(encoded)
			if err != nil {
				return "", fmt.Errorf("decode hex string: %w", err)
			}
			value = string(decoded)
		}
		b.WriteString(value)
		b.WriteByte(' ')
	}
	return strings.TrimSuffix(b.String(), " "), nil
}
