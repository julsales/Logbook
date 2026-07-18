package ingest

import (
	"fmt"
	"io"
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

var pdfTextLiteral = regexp.MustCompile(`\((?:\\.|[^\\])*\)`)

func (s *Service) ImportPDF(sourcePath string) (notes.Note, error) {
	if _, err := validateImportPath(sourcePath); err != nil {
		return notes.Note{}, err
	}
	if strings.ToLower(filepath.Ext(sourcePath)) != ".pdf" {
		return notes.Note{}, fmt.Errorf("not a PDF file")
	}
	text, err := extractPDFText(sourcePath)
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
	src, err := os.ReadFile(sourcePath)
	if err != nil {
		return notes.Note{}, fmt.Errorf("read PDF source: %w", err)
	}
	if err := platform.AtomicCreate(managedAbs, src, 0o600); err != nil {
		if err := platform.AtomicReplace(managedAbs, src, 0o600); err != nil {
			return notes.Note{}, fmt.Errorf("copy PDF into managed storage: %w", err)
		}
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

func extractPDFText(path string) (string, error) {
	f, err := os.Open(path)
	if err != nil {
		return "", err
	}
	defer f.Close()
	conf := model.NewDefaultConfiguration()
	ctx, err := api.ReadContext(f, conf)
	if err != nil {
		return "", fmt.Errorf("read PDF: %w", err)
	}
	var b strings.Builder
	for i := 1; i <= ctx.PageCount; i++ {
		r, err := pdfcpu.ExtractPageContent(ctx, i)
		if err != nil || r == nil {
			continue
		}
		raw, err := io.ReadAll(r)
		if err != nil {
			continue
		}
		for _, m := range pdfTextLiteral.FindAll(raw, -1) {
			s := string(m)
			s = s[1 : len(s)-1]
			s = strings.ReplaceAll(s, `\(`, "(")
			s = strings.ReplaceAll(s, `\)`, ")")
			s = strings.ReplaceAll(s, `\n`, "\n")
			s = strings.ReplaceAll(s, `\r`, "")
			b.WriteString(s)
			b.WriteByte(' ')
		}
		b.WriteString("\n\n")
	}
	return strings.TrimSpace(b.String()), nil
}
