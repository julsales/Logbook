package export

import (
	"fmt"
	"strings"

	"logbook/internal/platform"
)

func (s *Service) ExportPDF(noteID int64, destPath string) error {
	note, err := s.notes.Get(noteID)
	if err != nil {
		return err
	}
	safePath, err := validateExportPath(destPath)
	if err != nil {
		return fmt.Errorf("export pdf: %w", err)
	}
	body := markdownToPlainText(note.BodyMarkdown)
	pdf := minimalPDF(note.Title, body)
	if err := platform.AtomicReplace(safePath, pdf, 0o600); err != nil {
		return fmt.Errorf("export pdf: %w", err)
	}
	return s.recordExport("pdf", filepathBase(safePath))
}

func filepathBase(path string) string {
	if i := strings.LastIndexAny(path, `/\`); i >= 0 {
		return path[i+1:]
	}
	return path
}

func minimalPDF(title string, body string) []byte {
	const linesPerPage = 48
	lines := append([]string{title}, strings.Split(strings.TrimSpace(body), "\n")...)
	pageCount := (len(lines) + linesPerPage - 1) / linesPerPage
	if pageCount == 0 {
		pageCount = 1
	}

	kids := make([]string, pageCount)
	for page := range pageCount {
		kids[page] = fmt.Sprintf("%d 0 R", 4+page*2)
	}
	objects := []string{
		"1 0 obj<< /Type /Catalog /Pages 2 0 R >>endobj\n",
		fmt.Sprintf("2 0 obj<< /Type /Pages /Kids [%s] /Count %d >>endobj\n", strings.Join(kids, " "), pageCount),
		"3 0 obj<< /Type /Font /Subtype /Type1 /BaseFont /Helvetica >>endobj\n",
	}
	for page := range pageCount {
		start := page * linesPerPage
		end := min(start+linesPerPage, len(lines))
		content := "BT /F1 12 Tf 50 750 Td 14 TL "
		for _, line := range lines[start:end] {
			if strings.TrimSpace(line) == "" {
				content += "T* "
				continue
			}
			content += "(" + pdfEscape(line) + ") Tj T* "
		}
		content += "ET"
		pageID := 4 + page*2
		contentID := pageID + 1
		objects = append(objects,
			fmt.Sprintf("%d 0 obj<< /Type /Page /Parent 2 0 R /MediaBox [0 0 612 792] /Contents %d 0 R /Resources<< /Font<< /F1 3 0 R >> >> >>endobj\n", pageID, contentID),
			fmt.Sprintf("%d 0 obj<< /Length %d >>stream\n%s\nendstream endobj\n", contentID, len(content), content),
		)
	}
	var b strings.Builder
	b.WriteString("%PDF-1.4\n")
	offsets := make([]int, len(objects)+1)
	for i, obj := range objects {
		offsets[i+1] = b.Len()
		b.WriteString(obj)
	}
	xref := b.Len()
	b.WriteString(fmt.Sprintf("xref\n0 %d\n0000000000 65535 f \n", len(objects)+1))
	for i := 1; i <= len(objects); i++ {
		b.WriteString(fmt.Sprintf("%010d 00000 n \n", offsets[i]))
	}
	b.WriteString(fmt.Sprintf("trailer<< /Size %d /Root 1 0 R >>\nstartxref\n%d\n%%%%EOF\n", len(objects)+1, xref))
	return []byte(b.String())
}

func pdfEscape(s string) string {
	s = strings.ReplaceAll(s, `\`, `\\`)
	s = strings.ReplaceAll(s, `(`, `\(`)
	s = strings.ReplaceAll(s, `)`, `\)`)
	return s
}
