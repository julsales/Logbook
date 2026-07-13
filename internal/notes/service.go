package notes

import (
	"crypto/sha256"
	"fmt"
	"os"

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

func hashContent(body string) string {
	h := sha256.Sum256([]byte(body))
	return fmt.Sprintf("%x", h)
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
	contentHash := hashContent(body)
	if _, err := repo.updateWithHash(created.ID, title, body, contentHash); err != nil {
		_ = deleteMarkdownFile(metadata.FilesPath, relativePath)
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
	contentHash := hashContent(body)
	if _, err := repo.updateWithHash(created.ID, title, body, contentHash); err != nil {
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
		_ = repo.updateFileStatus(id, string(FileMissing))
		return note, nil
	}

	fileBody, readErr := os.ReadFile(filePath)
	if readErr != nil {
		_ = repo.updateFileStatus(id, string(FileMissing))
		return note, nil
	}

	fileHash := hashContent(string(fileBody))
	if note.BodyMarkdown != string(fileBody) {
		updated, updateErr := repo.updateWithHash(id, note.Title, string(fileBody), fileHash)
		if updateErr != nil {
			return Note{}, updateErr
		}
		_ = repo.updateFileStatus(id, string(FileOK))
		return updated, nil
	}

	return note, nil
}

func (s *Service) Update(id int64, title string, body string) (Note, error) {
	current, metadata, err := s.currentWorkspace()
	if err != nil {
		return Note{}, err
	}

	repo := newRepository(current.DB())
	existing, err := repo.get(id)
	if err != nil {
		return Note{}, err
	}

	if existing.SourcePath == "" {
		relativePath, pathErr := writeMarkdownFile(metadata.FilesPath, existing.ID, title, body)
		if pathErr != nil {
			return Note{}, pathErr
		}
		if pathErr := repo.updateSourcePath(existing.ID, relativePath); pathErr != nil {
			return Note{}, pathErr
		}
	} else {
		if _, err := writeMarkdownFileAt(metadata.FilesPath, existing.SourcePath, body); err != nil {
			return Note{}, err
		}
	}

	contentHash := hashContent(body)
	updated, err := repo.updateWithHash(id, title, body, contentHash)
	if err != nil {
		return Note{}, err
	}

	return updated, nil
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
	if err := repo.delete(id); err != nil {
		return err
	}
	if err := deleteMarkdownFile(metadata.FilesPath, note.SourcePath); err != nil {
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
		_ = repo.updateFileStatus(id, string(FileMissing))
		return Note{}, fmt.Errorf("reconcile note %d: %w", id, pathErr)
	}

	fileBody, err := os.ReadFile(filePath)
	if err != nil {
		_ = repo.updateFileStatus(id, string(FileMissing))
		return Note{}, fmt.Errorf("reconcile note %d: %w", id, err)
	}

	fileHash := hashContent(string(fileBody))
	if note.BodyMarkdown != string(fileBody) {
		updated, updateErr := repo.updateWithHash(id, note.Title, string(fileBody), fileHash)
		if updateErr != nil {
			return Note{}, updateErr
		}
		_ = repo.updateFileStatus(id, string(FileOK))
		return updated, nil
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
		return FileUnsafe, nil
	}

	_, statErr := os.Stat(filePath)
	if os.IsNotExist(statErr) {
		_ = newRepository(current.DB()).updateFileStatus(id, string(FileMissing))
		return FileMissing, nil
	}
	if statErr != nil {
		_ = newRepository(current.DB()).updateFileStatus(id, string(FileUnreadable))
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
			_ = repo.updateFileStatus(note.ID, string(FileMissing))
			result.Missing++
			continue
		}

		fileBody, readErr := os.ReadFile(filePath)
		if readErr != nil {
			_ = repo.updateFileStatus(note.ID, string(FileMissing))
			result.Missing++
			continue
		}

		if note.BodyMarkdown != string(fileBody) {
			fileHash := hashContent(string(fileBody))
			if _, err := repo.updateWithHash(note.ID, note.Title, string(fileBody), fileHash); err != nil {
				return result, err
			}
			_ = repo.updateFileStatus(note.ID, string(FileOK))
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
