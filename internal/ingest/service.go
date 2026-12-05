package ingest

import (
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"
	"time"

	"logbook/internal/notebooks"
	"logbook/internal/notes"
	"logbook/internal/platform"
	"logbook/internal/workspace"
)

type workspaceProvider interface {
	Current() (*workspace.Workspace, error)
}

type Service struct {
	notes            *notes.Service
	shelf            *notebooks.Service
	workspaces       workspaceProvider
	pdfTextExtractor func(string) (string, error)
}

type Progress struct {
	Current     int    `json:"current"`
	CurrentFile string `json:"currentFile"`
	Kind        string `json:"kind"`
	Total       int    `json:"total"`
}

func NewService(noteService *notes.Service, workspaces workspaceProvider) *Service {
	return &Service{
		notes:            noteService,
		shelf:            notebooks.NewService(workspaces, noteService),
		workspaces:       workspaces,
		pdfTextExtractor: ExtractPDFText,
	}
}

func (s *Service) ImportFile(sourcePath string) (notes.Note, error) {
	if _, err := validateImportPath(sourcePath); err != nil {
		return notes.Note{}, err
	}

	if err := rejectUnsupportedImport(sourcePath); err != nil {
		return notes.Note{}, err
	}

	body, err := readImportFile(sourcePath)
	if err != nil {
		return notes.Note{}, err
	}

	title := deriveTitle(sourcePath)
	sourceType, kind := classifySource(sourcePath)
	imported, err := s.notes.CreateImported(title, string(body), sourceType)
	if err != nil {
		return notes.Note{}, err
	}
	if err := s.recordImport(kind, filepath.Base(sourcePath)); err != nil {
		return notes.Note{}, err
	}

	return imported, nil
}

// ImportFileInto imports a text or Markdown file as a note in notebook. The
// empty name is Loose notes.
func (s *Service) ImportFileInto(sourcePath string, notebook string) (notes.Note, error) {
	return s.importInto(notebook, func() (notes.Note, error) { return s.ImportFile(sourcePath) })
}

// ImportPDFInto imports a PDF's text as a note in notebook.
func (s *Service) ImportPDFInto(sourcePath string, notebook string) (notes.Note, error) {
	return s.importInto(notebook, func() (notes.Note, error) { return s.ImportPDF(sourcePath) })
}

// importInto checks the notebook before anything is copied, so a wrong name
// never leaves a stray note behind.
func (s *Service) importInto(notebook string, importNote func() (notes.Note, error)) (notes.Note, error) {
	folder, err := s.shelf.Folder(notebook, "")
	if err != nil {
		return notes.Note{}, err
	}
	imported, err := importNote()
	if err != nil || folder == "" {
		return imported, err
	}
	return s.notes.MoveToFolder(imported.ID, folder)
}

func (s *Service) recordImport(kind string, sourcePath string) error {
	current, err := s.workspaces.Current()
	if err != nil {
		return err
	}
	now := time.Now().UTC().Format(time.RFC3339Nano)
	if _, err := current.DB().Exec(
		`INSERT INTO imports (kind, source_path, status, created_at, completed_at) VALUES (?, ?, ?, ?, ?)`,
		kind,
		sourcePath,
		"completed",
		now,
		now,
	); err != nil {
		return fmt.Errorf("record import: %w", err)
	}
	return nil
}

func rejectUnsupportedImport(path string) error {
	ext := strings.ToLower(filepath.Ext(path))
	switch ext {
	case ".pdf":
		return fmt.Errorf("PDF text extraction is not available yet; import Markdown or TXT instead")
	case ".md", ".markdown", ".txt":
		return nil
	default:
		return fmt.Errorf("unsupported import type %q; use .md, .markdown, or .txt", ext)
	}
}

func classifySource(path string) (string, string) {
	ext := strings.ToLower(filepath.Ext(path))
	if ext == ".md" || ext == ".markdown" {
		return "markdown", "markdown-file"
	}
	return "txt", "txt-file"
}

func deriveTitle(path string) string {
	base := filepath.Base(path)
	name := strings.TrimSuffix(base, filepath.Ext(base))
	replaced := strings.NewReplacer("-", " ", "_", " ", ".", " ").Replace(name)
	parts := strings.Fields(replaced)
	for i, part := range parts {
		parts[i] = strings.ToUpper(part[:1]) + strings.ToLower(part[1:])
	}
	if len(parts) == 0 {
		return "Imported Note"
	}
	return strings.Join(parts, " ")
}

func validateImportPath(raw string) (string, error) {
	for _, part := range strings.Split(filepath.ToSlash(raw), "/") {
		if part == ".." {
			return "", fmt.Errorf("import source path contains traversal components")
		}
	}

	clean := filepath.Clean(raw)
	abs, err := filepath.Abs(clean)
	if err != nil {
		return "", fmt.Errorf("cannot resolve import source path: %w", err)
	}

	if _, err := os.Stat(abs); err != nil {
		return "", fmt.Errorf("import source does not exist: %s", raw)
	}

	resolved, err := filepath.EvalSymlinks(abs)
	if err != nil {
		return "", fmt.Errorf("cannot resolve import source path: %w", err)
	}

	resolvedAbs, err := filepath.Abs(resolved)
	if err != nil {
		return "", fmt.Errorf("cannot resolve import source path: %w", err)
	}

	if resolvedAbs != abs {
		return "", fmt.Errorf("import source path escapes its declared root")
	}

	return abs, nil
}

func readImportFile(path string) ([]byte, error) {
	src, err := platform.OpenNoFollow(path)
	if err != nil {
		return nil, fmt.Errorf("open import source: %w", err)
	}
	defer src.Close()

	body, err := io.ReadAll(io.LimitReader(src, notes.MaxMarkdownFileBytes+1))
	if err != nil {
		return nil, fmt.Errorf("read import source: %w", err)
	}
	if int64(len(body)) > notes.MaxMarkdownFileBytes {
		return nil, fmt.Errorf("import source exceeds %d byte limit", notes.MaxMarkdownFileBytes)
	}
	return body, nil
}
