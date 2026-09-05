package ingest

import (
	"context"
	"crypto/sha256"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"time"

	"logbook/internal/notes"
	"logbook/internal/platform"
	"logbook/internal/workspace"
)

type workspaceProvider interface {
	Current() (*workspace.Workspace, error)
}

type Service struct {
	notes            *notes.Service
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

func vaultNamespace(sourceDir string) string {
	sum := sha256.Sum256([]byte(filepath.Clean(sourceDir)))
	return fmt.Sprintf("%x", sum[:8])
}

func (s *Service) ImportDirectory(sourceDir string, emit func(Progress)) (int, error) {
	return s.ImportDirectoryContext(context.Background(), sourceDir, emit)
}

func (s *Service) ImportDirectoryContext(ctx context.Context, sourceDir string, emit func(Progress)) (int, error) {
	resolvedSourceDir, err := validateImportPath(sourceDir)
	if err != nil {
		return 0, err
	}

	current, err := s.workspaces.Current()
	if err != nil {
		return 0, err
	}
	metadata, err := current.Metadata()
	if err != nil {
		return 0, err
	}
	resolvedFilesDir, err := filepath.EvalSymlinks(metadata.FilesPath)
	if err != nil {
		resolvedFilesDir = metadata.FilesPath
	}

	if strings.HasPrefix(resolvedSourceDir+string(filepath.Separator), resolvedFilesDir+string(filepath.Separator)) ||
		strings.HasPrefix(resolvedFilesDir+string(filepath.Separator), resolvedSourceDir+string(filepath.Separator)) ||
		resolvedSourceDir == resolvedFilesDir {
		return 0, fmt.Errorf("import source must not overlap with workspace files directory")
	}

	markdownFiles, err := collectMarkdownFiles(sourceDir)
	if err != nil {
		return 0, err
	}

	for index, sourcePath := range markdownFiles {
		if err := ctx.Err(); err != nil {
			return index, err
		}
		body, readErr := readImportFile(sourcePath)
		if readErr != nil {
			return index, readErr
		}

		vaultRelative, relErr := filepath.Rel(sourceDir, sourcePath)
		if relErr != nil {
			return index, fmt.Errorf("compute vault-relative path: %w", relErr)
		}
		display := filepath.ToSlash(vaultRelative)
		if emit != nil {
			emit(Progress{
				Current:     index + 1,
				CurrentFile: display,
				Kind:        "obsidian",
				Total:       len(markdownFiles),
			})
		}

		managedRelative := filepath.ToSlash(filepath.Join("imports", "obsidian", vaultNamespace(resolvedSourceDir), vaultRelative))
		_, importErr := s.notes.CreateImportedWithPath(deriveTitle(sourcePath), string(body), "obsidian", managedRelative)
		if importErr != nil {
			return index, importErr
		}
		if err := s.recordImport("obsidian-note", display); err != nil {
			return index, err
		}
	}

	return len(markdownFiles), nil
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

func collectMarkdownFiles(sourceDir string) ([]string, error) {
	var markdownFiles []string
	err := filepath.WalkDir(sourceDir, func(path string, entry os.DirEntry, walkErr error) error {
		if walkErr != nil {
			return walkErr
		}
		if platform.IsSymlinkOrReparse(path, entry) {
			if entry.IsDir() {
				return filepath.SkipDir
			}
			return nil
		}
		if entry.IsDir() {
			if entry.Name() == ".logbook" {
				return filepath.SkipDir
			}
			return nil
		}

		ext := strings.ToLower(filepath.Ext(path))
		if ext == ".md" || ext == ".markdown" {
			markdownFiles = append(markdownFiles, path)
		}
		return nil
	})
	if err != nil {
		return nil, fmt.Errorf("scan obsidian vault: %w", err)
	}
	slices.Sort(markdownFiles)
	return markdownFiles, nil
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
