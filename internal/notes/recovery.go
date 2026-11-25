package notes

import (
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"

	"logbook/internal/platform"
)

const MaxMarkdownFileBytes int64 = 16 << 20

const maxRelinkMarkdownBytes = MaxMarkdownFileBytes

type OrphanMarkdown struct {
	RelativePath string
	DisplayLabel string
}

func (s *Service) RestoreCachedCopy(id int64) (Note, error) {
	s.saveMu.Lock()
	defer s.saveMu.Unlock()

	current, metadata, err := s.currentWorkspace()
	if err != nil {
		return Note{}, err
	}
	repo := newRepository(current.DB())
	note, err := repo.get(id)
	if err != nil {
		return Note{}, err
	}
	if note.SourcePath == "" {
		return Note{}, fmt.Errorf("note has no managed Markdown path")
	}
	relativePath := note.SourcePath
	previousBody, createdFile, err := recoveryPreviousBody(metadata.FilesPath, relativePath)
	if err != nil {
		return Note{}, err
	}
	tx, err := current.DB().Begin()
	if err != nil {
		return Note{}, err
	}
	defer tx.Rollback()
	if err := writeRecoveryMarkdown(metadata.FilesPath, relativePath, note.BodyMarkdown, createdFile); err != nil {
		return Note{}, err
	}
	hash := hashContent(note.BodyMarkdown)
	txRepo := newRepository(tx)
	updated, err := txRepo.updateWithHash(id, note.Title, note.BodyMarkdown, hash)
	if err != nil {
		return Note{}, rollbackUpdatedNote(tx, metadata.FilesPath, relativePath, previousBody, createdFile, err)
	}
	if err := txRepo.markReconciled(id, FileOK); err != nil {
		return Note{}, rollbackUpdatedNote(tx, metadata.FilesPath, relativePath, previousBody, createdFile, err)
	}
	if err := tx.Commit(); err != nil {
		return s.changedOnSuccess(resolveUpdateCommit(current.DB(), note, hash, metadata.FilesPath, relativePath, previousBody, createdFile, err))
	}
	s.changed()
	return updated, nil
}

func (s *Service) RelinkFromPath(id int64, sourcePath string) (Note, error) {
	s.saveMu.Lock()
	defer s.saveMu.Unlock()

	current, metadata, err := s.currentWorkspace()
	if err != nil {
		return Note{}, err
	}
	repo := newRepository(current.DB())
	note, err := repo.get(id)
	if err != nil {
		return Note{}, err
	}
	if note.SourcePath == "" {
		return Note{}, fmt.Errorf("note has no managed Markdown path")
	}
	src, err := platform.OpenNoFollow(sourcePath)
	if err != nil {
		return Note{}, fmt.Errorf("open replacement: %w", err)
	}
	defer src.Close()
	info, err := src.Stat()
	if err != nil {
		return Note{}, fmt.Errorf("inspect replacement: %w", err)
	}
	if !info.Mode().IsRegular() {
		return Note{}, fmt.Errorf("replacement source must be a regular file")
	}
	if info.Size() > maxRelinkMarkdownBytes {
		return Note{}, fmt.Errorf("replacement source exceeds %d byte limit", maxRelinkMarkdownBytes)
	}
	body, err := io.ReadAll(io.LimitReader(src, maxRelinkMarkdownBytes+1))
	if err != nil {
		return Note{}, fmt.Errorf("read replacement: %w", err)
	}
	if int64(len(body)) > maxRelinkMarkdownBytes {
		return Note{}, fmt.Errorf("replacement source exceeds %d byte limit", maxRelinkMarkdownBytes)
	}
	previousBody, createdFile, err := recoveryPreviousBody(metadata.FilesPath, note.SourcePath)
	if err != nil {
		return Note{}, err
	}
	tx, err := current.DB().Begin()
	if err != nil {
		return Note{}, err
	}
	defer tx.Rollback()
	if err := writeRecoveryMarkdown(metadata.FilesPath, note.SourcePath, string(body), createdFile); err != nil {
		return Note{}, err
	}
	hash := hashContent(string(body))
	txRepo := newRepository(tx)
	title := note.Title
	if title == "" {
		title = strings.TrimSuffix(filepath.Base(note.SourcePath), filepath.Ext(note.SourcePath))
	}
	updated, err := txRepo.updateWithHash(id, title, string(body), hash)
	if err != nil {
		return Note{}, rollbackUpdatedNote(tx, metadata.FilesPath, note.SourcePath, previousBody, createdFile, err)
	}
	if err := txRepo.markReconciled(id, FileOK); err != nil {
		return Note{}, rollbackUpdatedNote(tx, metadata.FilesPath, note.SourcePath, previousBody, createdFile, err)
	}
	if err := tx.Commit(); err != nil {
		return s.changedOnSuccess(resolveUpdateCommit(current.DB(), note, hash, metadata.FilesPath, note.SourcePath, previousBody, createdFile, err))
	}
	s.changed()
	return updated, nil
}

func recoveryPreviousBody(filesDir string, relativePath string) ([]byte, bool, error) {
	fullPath, err := validateVaultPath(filesDir, relativePath)
	if err != nil {
		return nil, false, fmt.Errorf("resolve managed Markdown: %w", err)
	}
	body, err := readVaultMarkdown(fullPath)
	if err == nil {
		return body, false, nil
	}
	if os.IsNotExist(err) {
		return nil, true, nil
	}
	return nil, false, fmt.Errorf("read managed Markdown before recovery: %w", err)
}

func writeRecoveryMarkdown(filesDir string, relativePath string, body string, create bool) error {
	if create {
		if _, err := createMarkdownFileAt(filesDir, relativePath, body); err != nil {
			return fmt.Errorf("create recovered Markdown: %w", err)
		}
		return nil
	}
	if _, err := replaceMarkdownFileAt(filesDir, relativePath, body); err != nil {
		return fmt.Errorf("replace recovered Markdown: %w", err)
	}
	return nil
}

func (s *Service) RemoveFromWorkspace(id int64) error {
	return s.Delete(id)
}

func (s *Service) ListOrphanMarkdown() ([]OrphanMarkdown, error) {
	current, metadata, err := s.currentWorkspace()
	if err != nil {
		return nil, err
	}
	repo := newRepository(current.DB())
	notes, err := repo.listWithPaths()
	if err != nil {
		return nil, err
	}
	indexed := make(map[string]struct{}, len(notes))
	for _, note := range notes {
		indexed[filepath.ToSlash(filepath.Clean(note.SourcePath))] = struct{}{}
	}

	var orphans []OrphanMarkdown
	err = filepath.WalkDir(metadata.FilesPath, func(path string, d os.DirEntry, walkErr error) error {
		if walkErr != nil {
			return walkErr
		}
		rel, relErr := filepath.Rel(metadata.FilesPath, path)
		if relErr != nil {
			return relErr
		}
		relSlash := filepath.ToSlash(rel)
		if d.IsDir() {
			if relSlash == ".logbook" || strings.HasPrefix(relSlash, ".logbook/") {
				return filepath.SkipDir
			}
			return nil
		}
		if !strings.HasSuffix(strings.ToLower(relSlash), ".md") {
			return nil
		}
		if _, ok := indexed[relSlash]; ok {
			return nil
		}
		orphans = append(orphans, OrphanMarkdown{
			RelativePath: relSlash,
			DisplayLabel: filepath.Base(rel),
		})
		return nil
	})
	if err != nil {
		return nil, fmt.Errorf("scan managed Markdown: %w", err)
	}
	return orphans, nil
}
