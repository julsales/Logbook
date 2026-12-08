package notes

import (
	"crypto/sha256"
	"database/sql"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"sync"
	"time"

	"logbook/internal/workspace"
)

var ErrUnindexedMarkdown = errors.New("unindexed Markdown already exists at destination")

type workspaceProvider interface {
	Current() (*workspace.Workspace, error)
}

type Service struct {
	workspaces workspaceProvider
	saveMu     sync.Mutex
	// pathMu keeps file checks from running while a note file or a folder is
	// being moved: a reader in the middle of a move would see a missing file.
	pathMu   sync.RWMutex
	onChange func()
}

// SetOnChange registers a callback fired after any successful change to note
// content: create, edit, delete, import or reconciliation with the files on
// disk. It must be cheap and non-blocking, and is set once at wiring time.
func (s *Service) SetOnChange(fn func()) {
	s.onChange = fn
}

func (s *Service) changed() {
	if s.onChange != nil {
		s.onChange()
	}
}

// changedOnSuccess notifies listeners when a mutation that may have been
// recovered after a commit error ended without error.
func (s *Service) changedOnSuccess(note Note, err error) (Note, error) {
	if err == nil {
		s.changed()
	}
	return note, err
}

func NewService(workspaces workspaceProvider) *Service {
	return &Service{workspaces: workspaces}
}

func (s *Service) Create(title string, body string) (Note, error) {
	return s.createWithSource(title, body, "manual", "")
}

func (s *Service) CreateImported(title string, body string, source string) (Note, error) {
	return s.createWithSource(title, body, source, "")
}

func (s *Service) CreateImportedWithPath(title string, body string, source string, relativePath string) (Note, error) {
	return s.createWithSourceAndPath(title, body, source, relativePath)
}

func hashContent(body string) string {
	h := sha256.Sum256([]byte(body))
	return fmt.Sprintf("%x", h)
}

func (s *Service) createWithSource(title string, body string, source string, folder string) (Note, error) {
	current, metadata, err := s.currentWorkspace()
	if err != nil {
		return Note{}, err
	}
	if _, err := ResolveFolder(metadata.FilesPath, folder); err != nil {
		return Note{}, err
	}

	tx, err := current.DB().Begin()
	if err != nil {
		return Note{}, fmt.Errorf("begin note creation: %w", err)
	}
	defer tx.Rollback()
	repo := newRepository(tx)
	created, err := repo.create(title, body, source)
	if err != nil {
		return Note{}, err
	}

	relativePath, err := writeMarkdownFile(metadata.FilesPath, folder, created.ID, created.Title, created.BodyMarkdown)
	if err != nil {
		return Note{}, err
	}
	contentHash := hashContent(body)
	if _, err := repo.updateWithHash(created.ID, title, body, contentHash); err != nil {
		return Note{}, rollbackCreatedNote(tx, metadata.FilesPath, relativePath, err)
	}
	if err := repo.updateSourcePath(created.ID, relativePath); err != nil {
		return Note{}, rollbackCreatedNote(tx, metadata.FilesPath, relativePath, err)
	}
	result, err := repo.get(created.ID)
	if err != nil {
		return Note{}, rollbackCreatedNote(tx, metadata.FilesPath, relativePath, err)
	}
	if err := tx.Commit(); err != nil {
		return s.changedOnSuccess(resolveCreateCommit(current.DB(), created.ID, contentHash, metadata.FilesPath, relativePath, err))
	}
	s.changed()
	return result, nil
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
		if existing.BodyMarkdown == body && existing.Title == title {
			return existing, nil
		}
		result, err := s.UpdateWithHash(SaveRequest{
			ID:                  existing.ID,
			Title:               title,
			BodyMarkdown:        body,
			ExpectedContentHash: existing.ContentHash,
		})
		if err != nil {
			return Note{}, err
		}
		return result.Note, nil
	}
	fullPath, err := validateVaultPath(metadata.FilesPath, relativePath)
	if err != nil {
		return Note{}, err
	}
	if _, err := os.Lstat(fullPath); err == nil {
		return Note{}, fmt.Errorf("%w: %s", ErrUnindexedMarkdown, relativePath)
	} else if !os.IsNotExist(err) {
		return Note{}, fmt.Errorf("inspect import destination: %w", err)
	}

	tx, err := current.DB().Begin()
	if err != nil {
		return Note{}, fmt.Errorf("begin imported note creation: %w", err)
	}
	defer tx.Rollback()
	repo = newRepository(tx)
	created, err := repo.create(title, body, source)
	if err != nil {
		return Note{}, err
	}

	if err := repo.updateSourcePath(created.ID, relativePath); err != nil {
		return Note{}, err
	}
	if _, err := createMarkdownFileAt(metadata.FilesPath, relativePath, body); err != nil {
		return Note{}, err
	}
	contentHash := hashContent(body)
	if _, err := repo.updateWithHash(created.ID, title, body, contentHash); err != nil {
		return Note{}, rollbackCreatedNote(tx, metadata.FilesPath, relativePath, err)
	}
	result, err := repo.get(created.ID)
	if err != nil {
		return Note{}, rollbackCreatedNote(tx, metadata.FilesPath, relativePath, err)
	}
	if err := tx.Commit(); err != nil {
		return s.changedOnSuccess(resolveCreateCommit(current.DB(), created.ID, contentHash, metadata.FilesPath, relativePath, err))
	}
	s.changed()
	return result, nil
}

func (s *Service) Get(id int64) (Note, error) {
	s.pathMu.RLock()
	defer s.pathMu.RUnlock()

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
		if err := repo.updateFileStatus(id, FileUnsafe); err != nil {
			return Note{}, err
		}
		note.FileStatus = FileUnsafe
		return note, nil
	}

	fileBody, readErr := readVaultMarkdown(filePath)
	if readErr != nil {
		status := FileUnreadable
		if os.IsNotExist(readErr) {
			status = FileMissing
		}
		if err := repo.updateFileStatus(id, status); err != nil {
			return Note{}, err
		}
		note.FileStatus = status
		return note, nil
	}

	fileHash := hashContent(string(fileBody))
	if note.BodyMarkdown != string(fileBody) || note.ContentHash != fileHash {
		updated, updateErr := repo.updateWithHash(id, note.Title, string(fileBody), fileHash)
		if updateErr != nil {
			return Note{}, updateErr
		}
		if err := repo.markReconciled(id, FileOK); err != nil {
			return Note{}, err
		}
		s.changed()
		return repo.get(updated.ID)
	}
	if note.FileStatus != FileOK {
		if err := repo.markReconciled(id, FileOK); err != nil {
			return Note{}, err
		}
		return repo.get(id)
	}
	return note, nil
}

func (s *Service) UpdateWithHash(req SaveRequest) (SaveResult, error) {
	// ponytail: serialize saves globally for now; use per-note locks only if profiling shows contention.
	s.saveMu.Lock()
	defer s.saveMu.Unlock()
	s.pathMu.RLock()
	defer s.pathMu.RUnlock()

	current, metadata, err := s.currentWorkspace()
	if err != nil {
		return SaveResult{}, err
	}
	repo := newRepository(current.DB())
	note, err := repo.get(req.ID)
	if err != nil {
		return SaveResult{}, err
	}
	if note.SourcePath == "" {
		return s.nonWritableSave(repo, note, OutcomeMissing, FileMissing)
	}
	fullPath, pathErr := validateVaultPath(metadata.FilesPath, note.SourcePath)
	if pathErr != nil {
		return s.nonWritableSave(repo, note, OutcomeUnsafe, FileUnsafe)
	}
	fileBody, readErr := readVaultMarkdown(fullPath)
	if readErr != nil {
		if os.IsNotExist(readErr) {
			return s.nonWritableSave(repo, note, OutcomeMissing, FileMissing)
		}
		return s.nonWritableSave(repo, note, OutcomeUnreadable, FileUnreadable)
	}
	currentHash := hashContent(string(fileBody))
	outcome := OutcomeSaved
	recoverySnapshot := ""
	if currentHash != req.ExpectedContentHash {
		recoverySnapshot = filepath.Join(".logbook", "snapshots", fmt.Sprintf("%d-%d.md", req.ID, time.Now().UTC().UnixNano()))
		if _, err := createMarkdownFileAt(metadata.FilesPath, recoverySnapshot, string(fileBody)); err != nil {
			return SaveResult{}, fmt.Errorf("preserve conflicting external edit: %w", err)
		}
		outcome = OutcomeConflictResolved
	}

	tx, err := current.DB().Begin()
	if err != nil {
		return SaveResult{}, recoverMutation(err, deleteMarkdownFile(metadata.FilesPath, recoverySnapshot))
	}
	defer tx.Rollback()
	if _, err := replaceMarkdownFileAt(metadata.FilesPath, note.SourcePath, req.BodyMarkdown); err != nil {
		return SaveResult{}, recoverMutation(err, deleteMarkdownFile(metadata.FilesPath, recoverySnapshot))
	}
	newHash := hashContent(req.BodyMarkdown)
	txRepo := newRepository(tx)
	updated, err := txRepo.updateWithHash(req.ID, req.Title, req.BodyMarkdown, newHash)
	if err != nil {
		return SaveResult{}, recoverMutation(rollbackUpdatedNote(tx, metadata.FilesPath, note.SourcePath, fileBody, false, err), deleteMarkdownFile(metadata.FilesPath, recoverySnapshot))
	}
	if err := txRepo.markReconciled(req.ID, FileOK); err != nil {
		return SaveResult{}, recoverMutation(rollbackUpdatedNote(tx, metadata.FilesPath, note.SourcePath, fileBody, false, err), deleteMarkdownFile(metadata.FilesPath, recoverySnapshot))
	}
	updated, err = txRepo.get(req.ID)
	if err != nil {
		return SaveResult{}, recoverMutation(rollbackUpdatedNote(tx, metadata.FilesPath, note.SourcePath, fileBody, false, err), deleteMarkdownFile(metadata.FilesPath, recoverySnapshot))
	}
	if err := tx.Commit(); err != nil {
		updated, resolveErr := resolveUpdateCommit(current.DB(), note, newHash, metadata.FilesPath, note.SourcePath, fileBody, false, err)
		if resolveErr != nil {
			return SaveResult{}, recoverHashSaveCommit(resolveErr, recoverySnapshot)
		}
		s.changed()
		return SaveResult{Note: updated, Outcome: outcome, RecoverySnapshot: recoverySnapshot}, nil
	}
	s.changed()
	return SaveResult{Note: updated, Outcome: outcome, RecoverySnapshot: recoverySnapshot}, nil
}

func (s *Service) nonWritableSave(repo *repository, note Note, outcome SaveOutcome, status FileStatus) (SaveResult, error) {
	if err := repo.updateFileStatus(note.ID, status); err != nil {
		return SaveResult{}, err
	}
	note.FileStatus = status
	return SaveResult{Note: note, Outcome: outcome}, nil
}

func (s *Service) GetRecoverySnapshot(snapshotID string) (RecoverySnapshot, error) {
	_, metadata, err := s.currentWorkspace()
	if err != nil {
		return RecoverySnapshot{}, err
	}
	if snapshotID == "" || strings.Contains(snapshotID, "..") || filepath.IsAbs(snapshotID) {
		return RecoverySnapshot{}, fmt.Errorf("invalid recovery snapshot id")
	}
	relativePath := snapshotID
	if !strings.HasPrefix(filepath.ToSlash(relativePath), ".logbook/snapshots/") {
		relativePath = filepath.Join(".logbook", "snapshots", filepath.Base(snapshotID))
	}
	fullPath, err := validateVaultPath(metadata.FilesPath, relativePath)
	if err != nil {
		return RecoverySnapshot{}, fmt.Errorf("resolve recovery snapshot: %w", err)
	}
	body, info, err := readVaultFileLimited(fullPath, MaxMarkdownFileBytes)
	if err != nil {
		return RecoverySnapshot{}, fmt.Errorf("read recovery snapshot: %w", err)
	}
	noteID, err := recoverySnapshotNoteID(relativePath)
	if err != nil {
		return RecoverySnapshot{}, err
	}
	return RecoverySnapshot{
		ID:           filepath.ToSlash(relativePath),
		NoteID:       noteID,
		BodyMarkdown: string(body),
		CreatedAt:    info.ModTime().UTC().Format(time.RFC3339Nano),
	}, nil
}

func recoverySnapshotNoteID(relativePath string) (int64, error) {
	name := strings.TrimSuffix(filepath.Base(relativePath), filepath.Ext(relativePath))
	noteIDText, _, found := strings.Cut(name, "-")
	if !found {
		return 0, fmt.Errorf("invalid recovery snapshot id")
	}
	noteID, err := strconv.ParseInt(noteIDText, 10, 64)
	if err != nil || noteID <= 0 {
		return 0, fmt.Errorf("invalid recovery snapshot id")
	}
	return noteID, nil
}

func recoverHashSaveCommit(commitErr error, recoverySnapshot string) error {
	if recoverySnapshot == "" {
		return commitErr
	}
	return fmt.Errorf("%w; recovery snapshot preserved at %s", commitErr, recoverySnapshot)
}

func resolveCreateCommit(db *sql.DB, id int64, expectedHash string, filesDir string, relativePath string, commitErr error) (Note, error) {
	durable, err := newRepository(db).get(id)
	if err == nil && durable.ContentHash == expectedHash && durable.SourcePath == relativePath {
		return durable, nil
	}
	if errors.Is(err, sql.ErrNoRows) {
		return Note{}, recoverMutation(commitErr, deleteMarkdownFile(filesDir, relativePath))
	}
	return Note{}, fmt.Errorf("%w; commit outcome is ambiguous and Markdown was preserved for reconciliation", commitErr)
}

func resolveUpdateCommit(db *sql.DB, previous Note, expectedHash string, filesDir string, relativePath string, previousBody []byte, createdFile bool, commitErr error) (Note, error) {
	durable, err := newRepository(db).get(previous.ID)
	if err == nil && durable.ContentHash == expectedHash {
		return durable, nil
	}
	if err == nil && durable.ContentHash == previous.ContentHash && durable.BodyMarkdown == previous.BodyMarkdown {
		return Note{}, recoverMutation(commitErr, restoreUpdatedMarkdown(filesDir, relativePath, previousBody, createdFile))
	}
	return Note{}, fmt.Errorf("%w; commit outcome is ambiguous; Markdown file contains the attempted update and was left for reconciliation", commitErr)
}

func rollbackCreatedNote(tx *sql.Tx, filesDir string, relativePath string, primary error) error {
	rollbackErr := tx.Rollback()
	if errors.Is(rollbackErr, sql.ErrTxDone) {
		rollbackErr = nil
	}
	return recoverMutation(primary, rollbackErr, deleteMarkdownFile(filesDir, relativePath))
}

func rollbackUpdatedNote(tx *sql.Tx, filesDir string, relativePath string, previousBody []byte, createdFile bool, primary error) error {
	rollbackErr := tx.Rollback()
	if errors.Is(rollbackErr, sql.ErrTxDone) {
		rollbackErr = nil
	}
	return recoverMutation(primary, rollbackErr, restoreUpdatedMarkdown(filesDir, relativePath, previousBody, createdFile))
}

func restoreUpdatedMarkdown(filesDir string, relativePath string, previousBody []byte, createdFile bool) error {
	if createdFile {
		return deleteMarkdownFile(filesDir, relativePath)
	}
	_, err := replaceMarkdownFileAt(filesDir, relativePath, string(previousBody))
	return err
}

func recoverMutation(primary error, recoveryErrors ...error) error {
	var failures []error
	for _, err := range recoveryErrors {
		if err != nil {
			failures = append(failures, err)
		}
	}
	if len(failures) == 0 {
		return primary
	}
	return fmt.Errorf("%w; recovery failed: %v", primary, errors.Join(failures...))
}

func (s *Service) Delete(id int64) error {
	s.saveMu.Lock()
	defer s.saveMu.Unlock()

	current, metadata, err := s.currentWorkspace()
	if err != nil {
		return err
	}

	repo := newRepository(current.DB())
	note, err := repo.get(id)
	if err != nil {
		return err
	}

	trashDir := filepath.Join(metadata.FilesPath, ".logbook", "trash")
	stagedPath, stageErr := stageFile(metadata.FilesPath, note.ID, note.SourcePath)
	if stageErr != nil {
		return stageErr
	}
	tx, err := current.DB().Begin()
	if err != nil {
		return recoverMutation(err, restoreStagedFile(stagedPath, metadata.FilesPath, note.SourcePath))
	}
	defer tx.Rollback()
	if err := newRepository(tx).delete(id); err != nil {
		return recoverMutation(err, tx.Rollback(), restoreStagedFile(stagedPath, metadata.FilesPath, note.SourcePath))
	}
	if err := tx.Commit(); err != nil {
		return recoverMutation(err, restoreStagedFile(stagedPath, metadata.FilesPath, note.SourcePath))
	}
	s.changed()
	if stagedPath != "" {
		if err := os.RemoveAll(filepath.Join(trashDir, fmt.Sprintf("%d", note.ID))); err != nil {
			return fmt.Errorf("note deleted but staged file cleanup failed: %w", err)
		}
	}
	return nil
}

func (s *Service) List() ([]Summary, error) {
	current, metadata, err := s.currentWorkspace()
	if err != nil {
		return nil, err
	}
	repo := newRepository(current.DB())
	if err := recoverStagedDeletions(repo, metadata.FilesPath); err != nil {
		return nil, err
	}
	return repo.list()
}

func (s *Service) ReconcileNote(id int64) (Note, error) {
	s.pathMu.RLock()
	defer s.pathMu.RUnlock()

	current, metadata, err := s.currentWorkspace()
	if err != nil {
		return Note{}, err
	}

	repo := newRepository(current.DB())
	if err := recoverStagedDeletions(repo, metadata.FilesPath); err != nil {
		return Note{}, err
	}
	note, err := repo.get(id)
	if err != nil {
		return Note{}, err
	}
	if note.SourcePath == "" {
		return note, nil
	}

	filePath, pathErr := validateVaultPath(metadata.FilesPath, note.SourcePath)
	if pathErr != nil {
		if err := repo.updateFileStatus(id, FileUnsafe); err != nil {
			return Note{}, err
		}
		return Note{}, fmt.Errorf("reconcile note %d: %w", id, pathErr)
	}

	fileBody, err := readVaultMarkdown(filePath)
	if err != nil {
		status := FileUnreadable
		if os.IsNotExist(err) {
			status = FileMissing
		}
		if statusErr := repo.updateFileStatus(id, status); statusErr != nil {
			return Note{}, statusErr
		}
		return Note{}, fmt.Errorf("reconcile note %d: %w", id, err)
	}

	fileHash := hashContent(string(fileBody))
	if note.BodyMarkdown != string(fileBody) || note.ContentHash != fileHash {
		updated, updateErr := repo.updateWithHash(id, note.Title, string(fileBody), fileHash)
		if updateErr != nil {
			return Note{}, updateErr
		}
		if err := repo.markReconciled(id, FileOK); err != nil {
			return Note{}, err
		}
		s.changed()
		return repo.get(updated.ID)
	}
	if err := repo.markReconciled(id, FileOK); err != nil {
		return Note{}, err
	}
	return repo.get(note.ID)
}

func (s *Service) CheckFileStatus(id int64) (FileStatus, error) {
	s.pathMu.RLock()
	defer s.pathMu.RUnlock()

	current, metadata, err := s.currentWorkspace()
	if err != nil {
		return "", err
	}

	repo := newRepository(current.DB())
	note, noteErr := repo.get(id)
	if noteErr != nil {
		return "", noteErr
	}

	if note.SourcePath == "" {
		return FileOK, nil
	}

	filePath, pathErr := validateVaultPath(metadata.FilesPath, note.SourcePath)
	if pathErr != nil {
		if err := repo.updateFileStatus(id, FileUnsafe); err != nil {
			return "", err
		}
		return FileUnsafe, nil
	}

	_, statErr := os.Stat(filePath)
	if os.IsNotExist(statErr) {
		if err := repo.updateFileStatus(id, FileMissing); err != nil {
			return "", err
		}
		return FileMissing, nil
	}
	if statErr != nil {
		if err := repo.updateFileStatus(id, FileUnreadable); err != nil {
			return "", err
		}
		return FileUnreadable, nil
	}
	if err := repo.updateFileStatus(id, FileOK); err != nil {
		return "", err
	}
	return FileOK, nil
}

func (s *Service) ReconcileAll() (ReconcileResult, error) {
	s.pathMu.RLock()
	defer s.pathMu.RUnlock()

	current, metadata, err := s.currentWorkspace()
	if err != nil {
		return ReconcileResult{}, err
	}

	repo := newRepository(current.DB())
	if err := recoverStagedDeletions(repo, metadata.FilesPath); err != nil {
		return ReconcileResult{}, err
	}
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
			if err := repo.updateFileStatus(note.ID, FileUnsafe); err != nil {
				return result, err
			}
			result.Missing++
			continue
		}

		fileBody, readErr := readVaultMarkdown(filePath)
		if readErr != nil {
			status := FileUnreadable
			if os.IsNotExist(readErr) {
				status = FileMissing
			}
			if err := repo.updateFileStatus(note.ID, status); err != nil {
				return result, err
			}
			result.Missing++
			continue
		}

		fileHash := hashContent(string(fileBody))
		if note.BodyMarkdown != string(fileBody) || note.ContentHash != fileHash {
			if _, err := repo.updateWithHash(note.ID, note.Title, string(fileBody), fileHash); err != nil {
				return result, err
			}
			if err := repo.markReconciled(note.ID, FileOK); err != nil {
				return result, err
			}
			result.Reconciled++
		} else if err := repo.markReconciled(note.ID, FileOK); err != nil {
			return result, err
		}
	}

	if result.Reconciled > 0 {
		s.changed()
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

func stageFile(filesDir string, noteID int64, relativePath string) (string, error) {
	if relativePath == "" {
		return "", nil
	}

	fullPath, err := validateVaultPath(filesDir, relativePath)
	if err != nil {
		return "", fmt.Errorf("validate file before staging: %w", err)
	}

	if _, statErr := os.Stat(fullPath); statErr != nil {
		if os.IsNotExist(statErr) {
			return "", nil
		}
		return "", fmt.Errorf("inspect file before staging: %w", statErr)
	}

	stagedRelative := filepath.Join(".logbook", "trash", fmt.Sprintf("%d", noteID), filepath.Clean(relativePath))
	stagedPath, err := prepareMarkdownPath(filesDir, stagedRelative)
	if err != nil {
		return "", fmt.Errorf("prepare staged deletion path: %w", err)
	}
	if _, err := os.Lstat(stagedPath); err == nil {
		return "", fmt.Errorf("staged deletion already exists for note %d", noteID)
	} else if !os.IsNotExist(err) {
		return "", fmt.Errorf("inspect staged deletion: %w", err)
	}
	if err := os.Rename(fullPath, stagedPath); err != nil {
		return "", fmt.Errorf("stage file for deletion: %w", err)
	}

	return stagedPath, nil
}

func restoreStagedFile(stagedPath string, filesDir string, relativePath string) error {
	if stagedPath == "" || relativePath == "" {
		return nil
	}

	stagedRelative, err := filepath.Rel(filesDir, stagedPath)
	if err != nil {
		return fmt.Errorf("resolve staged file path: %w", err)
	}
	stagedPath, err = validateVaultPath(filesDir, stagedRelative)
	if err != nil {
		return fmt.Errorf("validate staged file path: %w", err)
	}
	stagedInfo, statErr := os.Lstat(stagedPath)
	if statErr != nil {
		if os.IsNotExist(statErr) {
			return nil
		}
		return fmt.Errorf("inspect staged file before restore: %w", statErr)
	}
	if stagedInfo.Mode()&os.ModeSymlink != 0 {
		return fmt.Errorf("staged file must not be a symlink")
	}

	fullPath, err := validateVaultPath(filesDir, relativePath)
	if err != nil {
		return err
	}

	if err := os.MkdirAll(filepath.Dir(fullPath), 0o700); err != nil {
		return err
	}
	if _, err := os.Lstat(fullPath); err == nil {
		return fmt.Errorf("cannot restore staged file: destination already exists")
	} else if !os.IsNotExist(err) {
		return fmt.Errorf("inspect restore destination: %w", err)
	}
	if err := os.Link(stagedPath, fullPath); err != nil {
		return fmt.Errorf("restore staged file: %w", err)
	}
	if err := os.Remove(stagedPath); err != nil {
		_ = os.Remove(fullPath)
		return fmt.Errorf("remove staged file after restore: %w", err)
	}
	return nil
}

func recoverStagedDeletions(repo *repository, filesDir string) error {
	trashRelative := filepath.Join(".logbook", "trash")
	trashDir, err := validateVaultPath(filesDir, trashRelative)
	if err != nil {
		if os.IsNotExist(err) {
			return nil
		}
		return fmt.Errorf("validate trash directory: %w", err)
	}
	entries, err := os.ReadDir(trashDir)
	if os.IsNotExist(err) {
		return nil
	}
	if err != nil {
		return fmt.Errorf("read trash directory: %w", err)
	}
	for _, entry := range entries {
		if !entry.IsDir() {
			return fmt.Errorf("unexpected staged deletion entry %q", entry.Name())
		}
		noteID, err := strconv.ParseInt(entry.Name(), 10, 64)
		if err != nil {
			return fmt.Errorf("invalid staged deletion directory %q", entry.Name())
		}
		note, err := repo.get(noteID)
		noteTrashDir := filepath.Join(trashDir, entry.Name())
		if errors.Is(err, sql.ErrNoRows) {
			if err := os.RemoveAll(noteTrashDir); err != nil {
				return fmt.Errorf("purge committed deletion for note %d: %w", noteID, err)
			}
			continue
		}
		if err != nil {
			return err
		}
		stagedPath := filepath.Join(noteTrashDir, filepath.Clean(note.SourcePath))
		if err := restoreStagedFile(stagedPath, filesDir, note.SourcePath); err != nil {
			return fmt.Errorf("recover interrupted deletion for note %d: %w", note.ID, err)
		}
		if err := os.RemoveAll(noteTrashDir); err != nil {
			return fmt.Errorf("clean recovered deletion for note %d: %w", note.ID, err)
		}
	}
	return nil
}
