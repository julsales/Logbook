package notes

import (
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"
)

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
	if _, err := createMarkdownFileAt(metadata.FilesPath, relativePath, note.BodyMarkdown); err != nil {
		// If file exists already, replace it with cached body.
		if _, replaceErr := replaceMarkdownFileAt(metadata.FilesPath, relativePath, note.BodyMarkdown); replaceErr != nil {
			return Note{}, fmt.Errorf("restore cached Markdown: %w", err)
		}
	}
	hash := hashContent(note.BodyMarkdown)
	tx, err := current.DB().Begin()
	if err != nil {
		return Note{}, err
	}
	defer tx.Rollback()
	txRepo := newRepository(tx)
	updated, err := txRepo.updateWithHash(id, note.Title, note.BodyMarkdown, hash)
	if err != nil {
		return Note{}, err
	}
	if err := txRepo.markReconciled(id, string(FileOK)); err != nil {
		return Note{}, err
	}
	if err := tx.Commit(); err != nil {
		return Note{}, err
	}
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
	info, err := os.Lstat(sourcePath)
	if err != nil {
		return Note{}, fmt.Errorf("inspect replacement: %w", err)
	}
	if info.Mode()&os.ModeSymlink != 0 {
		return Note{}, fmt.Errorf("replacement source must not be a symlink")
	}
	if !info.Mode().IsRegular() {
		return Note{}, fmt.Errorf("replacement source must be a regular file")
	}
	src, err := os.Open(sourcePath)
	if err != nil {
		return Note{}, fmt.Errorf("open replacement: %w", err)
	}
	defer src.Close()
	body, err := io.ReadAll(src)
	if err != nil {
		return Note{}, fmt.Errorf("read replacement: %w", err)
	}
	if _, err := replaceMarkdownFileAt(metadata.FilesPath, note.SourcePath, string(body)); err != nil {
		if _, createErr := createMarkdownFileAt(metadata.FilesPath, note.SourcePath, string(body)); createErr != nil {
			return Note{}, fmt.Errorf("copy replacement into managed storage: %w", err)
		}
	}
	hash := hashContent(string(body))
	tx, err := current.DB().Begin()
	if err != nil {
		return Note{}, err
	}
	defer tx.Rollback()
	txRepo := newRepository(tx)
	title := note.Title
	if title == "" {
		title = strings.TrimSuffix(filepath.Base(note.SourcePath), filepath.Ext(note.SourcePath))
	}
	updated, err := txRepo.updateWithHash(id, title, string(body), hash)
	if err != nil {
		return Note{}, err
	}
	if err := txRepo.markReconciled(id, string(FileOK)); err != nil {
		return Note{}, err
	}
	if err := tx.Commit(); err != nil {
		return Note{}, err
	}
	return updated, nil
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
			DisplayLabel: filepath.Base(relSlash),
		})
		return nil
	})
	if err != nil {
		return nil, fmt.Errorf("scan managed Markdown: %w", err)
	}
	return orphans, nil
}
