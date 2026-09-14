package sourcedocs

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"io"
	"log/slog"
	"os"
	"path/filepath"
	"strings"

	"logbook/internal/ingest"
	"logbook/internal/platform"
	"logbook/internal/workspace"
)

const maxSidecarBytes = 16 << 20

type workspaceProvider interface {
	Current() (*workspace.Workspace, error)
}

type Service struct {
	workspaces  workspaceProvider
	extractText func(string) (string, error)
	kbIndexer   KBIndexer
	logger      *slog.Logger
}

type Document struct {
	ID          int64  `json:"id"`
	Title       string `json:"title"`
	RelPath     string `json:"relPath"`
	ContentHash string `json:"contentHash"`
	CreatedAt   string `json:"createdAt"`
}

func NewService(workspaces workspaceProvider, logger *slog.Logger) *Service {
	return &Service{
		workspaces:  workspaces,
		extractText: ingest.ExtractPDFText,
		logger:      logger,
	}
}

func (s *Service) Import(sourcePath string) (Document, error) {
	if _, err := validateSourcePath(sourcePath); err != nil {
		return Document{}, err
	}
	if strings.ToLower(filepath.Ext(sourcePath)) != ".pdf" {
		return Document{}, fmt.Errorf("not a PDF file")
	}

	info, err := os.Lstat(sourcePath)
	if err != nil {
		return Document{}, fmt.Errorf("source does not exist: %s", filepath.Base(sourcePath))
	}
	if info.Mode()&os.ModeSymlink != 0 || !info.Mode().IsRegular() {
		return Document{}, fmt.Errorf("source must be a regular file")
	}
	if info.Size() > ingest.MaxPDFFileBytes {
		return Document{}, fmt.Errorf("PDF exceeds %d byte limit", ingest.MaxPDFFileBytes)
	}

	contentHash, err := hashFile(sourcePath)
	if err != nil {
		return Document{}, err
	}

	text, err := s.extractText(sourcePath)
	if err != nil {
		return Document{}, err
	}

	current, err := s.workspaces.Current()
	if err != nil {
		return Document{}, err
	}
	metadata, err := current.Metadata()
	if err != nil {
		return Document{}, err
	}

	title := deriveTitle(sourcePath)
	safeBase := filepath.Base(sourcePath)
	relPath := filepath.ToSlash(filepath.Join("kb", "pdf", contentHash, safeBase))
	managedAbs := filepath.Join(metadata.FilesPath, filepath.FromSlash(relPath))
	if err := os.MkdirAll(filepath.Dir(managedAbs), 0o700); err != nil {
		return Document{}, err
	}
	if err := copyManagedFile(sourcePath, managedAbs); err != nil {
		return Document{}, fmt.Errorf("copy PDF into managed storage: %w", err)
	}

	sidecarRel := relPath + ".txt"
	sidecarAbs := filepath.Join(metadata.FilesPath, filepath.FromSlash(sidecarRel))
	if err := platform.AtomicCreate(sidecarAbs, []byte(text), 0o600); err != nil {
		return Document{}, fmt.Errorf("write extracted text sidecar: %w", err)
	}

	doc, err := newRepository(current.DB()).insert(title, relPath, contentHash)
	if err != nil {
		return Document{}, err
	}

	if s.logger != nil {
		s.logger.Info("source document imported",
			"id", doc.ID,
			"title", doc.Title,
			"rel_path", doc.RelPath,
			"content_hash", doc.ContentHash,
		)
	}

	return doc, nil
}

func (s *Service) Get(id int64) (Document, error) {
	current, err := s.workspaces.Current()
	if err != nil {
		return Document{}, err
	}
	return newRepository(current.DB()).getRequired(id)
}

func (s *Service) Text(ctx context.Context, id int64) (string, error) {
	if err := ctx.Err(); err != nil {
		return "", err
	}

	current, err := s.workspaces.Current()
	if err != nil {
		return "", err
	}
	metadata, err := current.Metadata()
	if err != nil {
		return "", err
	}

	doc, err := newRepository(current.DB()).getRequired(id)
	if err != nil {
		return "", err
	}

	sidecarRel := doc.RelPath + ".txt"
	sidecarAbs, err := resolveManagedRel(metadata.FilesPath, sidecarRel)
	if err != nil {
		return "", fmt.Errorf("resolve extracted text sidecar: %w", err)
	}
	f, err := platform.OpenRegularNoFollow(sidecarAbs)
	if err != nil {
		return "", fmt.Errorf("read extracted text sidecar: %w", err)
	}
	defer f.Close()
	content, err := io.ReadAll(io.LimitReader(f, maxSidecarBytes+1))
	if err != nil {
		return "", fmt.Errorf("read extracted text sidecar: %w", err)
	}
	if int64(len(content)) > maxSidecarBytes {
		return "", fmt.Errorf("extracted text sidecar exceeds %d byte limit", maxSidecarBytes)
	}

	if s.logger != nil {
		s.logger.Info("source document text loaded",
			"id", doc.ID,
			"rel_path", doc.RelPath,
		)
	}

	return string(content), nil
}

func (s *Service) Remove(id int64) error {
	current, err := s.workspaces.Current()
	if err != nil {
		return err
	}
	metadata, err := current.Metadata()
	if err != nil {
		return err
	}
	repo := newRepository(current.DB())
	doc, err := repo.getRequired(id)
	if err != nil {
		return err
	}

	managedAbs, err := resolveManagedRel(metadata.FilesPath, doc.RelPath)
	if err != nil {
		return err
	}
	sidecarAbs, err := resolveManagedRel(metadata.FilesPath, doc.RelPath+".txt")
	if err != nil {
		return err
	}
	_ = os.Remove(sidecarAbs)
	_ = os.Remove(managedAbs)
	_ = os.Remove(filepath.Dir(managedAbs))

	if err := repo.delete(id); err != nil {
		return err
	}
	if s.kbIndexer != nil {
		_ = s.kbIndexer.RemoveKB(id)
	}
	if s.logger != nil {
		s.logger.Info("source document removed", "id", doc.ID)
	}
	return nil
}

func hashFile(path string) (string, error) {
	f, err := platform.OpenRegularNoFollow(path)
	if err != nil {
		return "", fmt.Errorf("read source file: %w", err)
	}
	defer f.Close()

	h := sha256.New()
	n, err := io.Copy(h, io.LimitReader(f, ingest.MaxPDFFileBytes+1))
	if err != nil {
		return "", fmt.Errorf("hash source file: %w", err)
	}
	if n > ingest.MaxPDFFileBytes {
		return "", fmt.Errorf("PDF exceeds %d byte limit", ingest.MaxPDFFileBytes)
	}
	return hex.EncodeToString(h.Sum(nil)), nil
}

func copyManagedFile(sourcePath, managedPath string) error {
	source, err := platform.OpenRegularNoFollow(sourcePath)
	if err != nil {
		return fmt.Errorf("read source: %w", err)
	}
	defer source.Close()
	return platform.AtomicCreateFromReader(managedPath, io.LimitReader(source, ingest.MaxPDFFileBytes), 0o600)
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
		return "Source Document"
	}
	return strings.Join(parts, " ")
}
