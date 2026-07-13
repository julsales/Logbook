package notes

import (
	"fmt"
	"os"
	"path/filepath"
	"time"

	"logbook/internal/platform"
	"logbook/internal/workspace"
)

type workspaceProvider interface {
	Current() (*workspace.Workspace, error)
}

type Service struct {
	workspaces workspaceProvider
}

func NewService(workspaces workspaceProvider) *Service {
	return &Service{workspaces: workspaces}
}

func (s *Service) Create(title string, body string) (Note, error) {
	return s.createWithSource(title, body, "manual")
}

func (s *Service) CreateImported(title string, body string, source string) (Note, error) {
	return s.createWithSource(title, body, source)
}

func (s *Service) CreateImportedWithPath(title string, body string, source string, relativePath string) (Note, error) {
	return s.createWithSourceAndPath(title, body, source, relativePath)
}

func (s *Service) createWithSource(title string, body string, source string) (Note, error) {
	current, metadata, err := s.currentWorkspace()
	if err != nil {
		return Note{}, err
	}
	repo := newRepository(current.DB())
	created, err := repo.create(title, body, source)
	if err != nil {
		return Note{}, err
	}
	relativePath, err := writeMarkdownFile(metadata.FilesPath, created.ID, created.Title, created.BodyMarkdown)
	if err != nil {
		_ = repo.delete(created.ID)
		return Note{}, err
	}
	if err := repo.updateSourcePath(created.ID, relativePath); err != nil {
		_ = deleteMarkdownFile(metadata.FilesPath, relativePath)
		_ = repo.delete(created.ID)
		return Note{}, err
	}
	return repo.get(created.ID)
}

func (s *Service) createWithSourceAndPath(title string, body string, source string, relativePath string) (Note, error) {
	current, metadata, err := s.currentWorkspace()
	if err != nil {
		return Note{}, err
	}
	repo := newRepository(current.DB())
	if existing, found, findErr := repo.findBySourcePath(relativePath); findErr != nil {
		return Note{}, findErr
	} else if found {
		return existing, nil
	}
	created, err := repo.create(title, body, source)
	if err != nil {
		return Note{}, err
	}
	if err := repo.updateSourcePath(created.ID, relativePath); err != nil {
		_ = repo.delete(created.ID)
		return Note{}, err
	}
	if _, err := writeMarkdownFileAt(metadata.FilesPath, relativePath, body); err != nil {
		_ = repo.delete(created.ID)
		return Note{}, err
	}
	return repo.get(created.ID)
}

func (s *Service) Get(id int64) (Note, error) {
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
		return note, nil
	}
	filePath, pathErr := validateVaultPath(metadata.FilesPath, note.SourcePath)
	if pathErr != nil {
		_ = repo.updateFileStatus(id, "unsafe_path")
		return note, fmt.Errorf("reconcile note %d: %w", id, pathErr)
	}
	fileBody, readErr := os.ReadFile(filePath)
	if readErr != nil {
		status := "missing"
		if !os.IsNotExist(readErr) {
			status = "unreadable"
		}
		_ = repo.updateFileStatus(id, status)
		return note, nil
	}
	if note.BodyMarkdown != string(fileBody) {
		hash := HashContent(string(fileBody))
		now := time.Now().UTC().Format(time.RFC3339Nano)
		if _, err := current.DB().Exec(
			`UPDATE notes SET body_markdown = ?, content_hash = ?, file_status = 'ok', last_reconciled_at = ?, updated_at = ? WHERE id = ?`,
			string(fileBody), hash, now, now, id,
		); err != nil {
			return Note{}, err
		}
		return repo.get(id)
	}
	return note, nil
}

func (s *Service) Update(id int64, title string, body string) (Note, error) {
	result, err := s.UpdateWithHash(id, title, body, "")
	if err != nil {
		return Note{}, err
	}
	return result.Note, nil
}

func (s *Service) UpdateWithHash(id int64, title string, body string, expectedHash string) (SaveResult, error) {
	current, metadata, err := s.currentWorkspace()
	if err != nil {
		return SaveResult{}, err
	}
	repo := newRepository(current.DB())
	existing, err := repo.get(id)
	if err != nil {
		return SaveResult{}, err
	}
	if expectedHash != "" && existing.ContentHash != "" && existing.ContentHash != expectedHash {
		snapshotDir := filepath.Join(metadata.FilesPath, ".logbook", "snapshots")
		_ = os.MkdirAll(snapshotDir, 0o700)
		snapPath := filepath.Join(snapshotDir, fmt.Sprintf("%d-%s.md", id, time.Now().UTC().Format("20060102T150405")))
		_ = platform.AtomicCreate(snapPath, []byte(existing.BodyMarkdown), 0o600)
		newHash := HashContent(body)
		if existing.SourcePath != "" {
			if _, err := writeMarkdownFileAt(metadata.FilesPath, existing.SourcePath, body); err != nil {
				if _, statErr := os.Stat(snapPath); statErr == nil {
					_ = os.Remove(snapPath)
				}
				return SaveResult{}, err
			}
		} else {
			relativePath, pathErr := writeMarkdownFile(metadata.FilesPath, existing.ID, title, body)
			if pathErr != nil {
				return SaveResult{}, pathErr
			}
			if err := repo.updateSourcePath(existing.ID, relativePath); err != nil {
				return SaveResult{}, err
			}
		}
		updated, err := repo.updateWithHash(id, title, body, newHash)
		if err != nil {
			return SaveResult{}, err
		}
		return SaveResult{Note: updated, Outcome: SaveOutcomeConflict, SnapshotPath: snapPath}, nil
	}
	newHash := HashContent(body)
	if existing.SourcePath != "" {
		if _, err := writeMarkdownFileAt(metadata.FilesPath, existing.SourcePath, body); err != nil {
			return SaveResult{}, err
		}
	} else {
		relativePath, pathErr := writeMarkdownFile(metadata.FilesPath, existing.ID, title, body)
		if pathErr != nil {
			return SaveResult{}, pathErr
		}
		if err := repo.updateSourcePath(existing.ID, relativePath); err != nil {
			return SaveResult{}, err
		}
	}
	updated, err := repo.updateWithHash(id, title, body, newHash)
	if err != nil {
		return SaveResult{}, err
	}
	return SaveResult{Note: updated, Outcome: SaveOutcomeSaved}, nil
}

func (s *Service) Delete(id int64) error {
	current, metadata, err := s.currentWorkspace()
	if err != nil {
		return err
	}
	repo := newRepository(current.DB())
	note, err := repo.get(id)
	if err != nil {
		return err
	}
	if note.SourcePath != "" {
		fullPath, pathErr := validateVaultPath(metadata.FilesPath, note.SourcePath)
		if pathErr == nil {
			trashDir := filepath.Join(metadata.FilesPath, ".logbook", "trash")
			if mkdirErr := os.MkdirAll(trashDir, 0o700); mkdirErr == nil {
				trashPath := filepath.Join(trashDir, fmt.Sprintf("%d-%s", id, filepath.Base(note.SourcePath)))
				if renameErr := os.Rename(fullPath, trashPath); renameErr == nil {
					defer func() {
						if recoveryErr := recover(); recoveryErr != nil {
							_ = os.Rename(trashPath, fullPath)
							panic(recoveryErr)
						}
					}()
				}
			}
		}
	}
	if err := repo.delete(id); err != nil {
		return err
	}
	return nil
}

func (s *Service) List() ([]Summary, error) {
	current, _, err := s.currentWorkspace()
	if err != nil {
		return nil, err
	}
	return newRepository(current.DB()).list()
}

func (s *Service) ReconcileNote(id int64) (Note, error) {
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
		return note, nil
	}
	filePath, pathErr := validateVaultPath(metadata.FilesPath, note.SourcePath)
	if pathErr != nil {
		_ = repo.updateFileStatus(id, "unsafe_path")
		return note, nil
	}
	fileBody, err := os.ReadFile(filePath)
	if err != nil {
		if os.IsNotExist(err) {
			_ = repo.updateFileStatus(id, "missing")
		} else {
			_ = repo.updateFileStatus(id, "unreadable")
		}
		return note, nil
	}
	if note.BodyMarkdown != string(fileBody) {
		hash := HashContent(string(fileBody))
		if _, err := repo.updateWithHash(id, note.Title, string(fileBody), hash); err != nil {
			return Note{}, err
		}
		return repo.get(id)
	}
	return note, nil
}

func (s *Service) CheckFileStatus(id int64) (FileStatus, error) {
	current, metadata, err := s.currentWorkspace()
	if err != nil {
		return "", err
	}
	note, noteErr := newRepository(current.DB()).get(id)
	if noteErr != nil {
		return "", noteErr
	}
	if note.SourcePath == "" {
		return FileOK, nil
	}
	filePath, pathErr := validateVaultPath(metadata.FilesPath, note.SourcePath)
	if pathErr != nil {
		_ = newRepository(current.DB()).updateFileStatus(id, "unsafe_path")
		return FileUnsafe, nil
	}
	_, statErr := os.Stat(filePath)
	if os.IsNotExist(statErr) {
		_ = newRepository(current.DB()).updateFileStatus(id, "missing")
		return FileMissing, nil
	}
	if statErr != nil {
		_ = newRepository(current.DB()).updateFileStatus(id, "unreadable")
		return FileUnreadable, nil
	}
	return FileOK, nil
}

func (s *Service) ReconcileAll() (ReconcileResult, error) {
	current, metadata, err := s.currentWorkspace()
	if err != nil {
		return ReconcileResult{}, err
	}
	repo := newRepository(current.DB())
	notes, err := repo.listWithPaths()
	if err != nil {
		return ReconcileResult{}, err
	}
	result := ReconcileResult{}
	for _, note := range notes {
		if note.SourcePath == "" {
			continue
		}
		filePath, pathErr := validateVaultPath(metadata.FilesPath, note.SourcePath)
		if pathErr != nil {
			_ = repo.updateFileStatus(note.ID, "unsafe_path")
			result.Missing++
			continue
		}
		fileBody, readErr := os.ReadFile(filePath)
		if readErr != nil {
			if os.IsNotExist(readErr) {
				_ = repo.updateFileStatus(note.ID, "missing")
			} else {
				_ = repo.updateFileStatus(note.ID, "unreadable")
			}
			result.Missing++
			continue
		}
		if note.BodyMarkdown != string(fileBody) {
			hash := HashContent(string(fileBody))
			if _, err := repo.updateWithHash(note.ID, note.Title, string(fileBody), hash); err != nil {
				return result, err
			}
			result.Reconciled++
		}
	}
	return result, nil
}

func (s *Service) currentWorkspace() (*workspace.Workspace, workspace.WorkspaceMetadata, error) {
	current, err := s.workspaces.Current()
	if err != nil {
		return nil, workspace.WorkspaceMetadata{}, err
	}
	metadata, err := current.Metadata()
	if err != nil {
		return nil, workspace.WorkspaceMetadata{}, fmt.Errorf("workspace metadata: %w", err)
	}
	return current, metadata, nil
}