package notes

import (
	"database/sql"
	"errors"
	"fmt"
	"os"
	"path"
	"path/filepath"
	"strconv"
	"strings"
	"time"
)

// TrashFolder is the hidden folder of the files folder that holds the
// Markdown files of trashed notes and notebooks, one subfolder per trash item.
const TrashFolder = ".trash"

const (
	TrashKindNote     = "note"
	TrashKindNotebook = "notebook"
)

var (
	ErrInTrash           = errors.New("the note is in the trash")
	ErrTrashItemNotFound = errors.New("trash item not found")
)

// TrashItem is one deleted note or notebook. OriginalFolder is the folder it
// was in (a note) or was (a notebook); Metadata is opaque data the caller
// stored with it.
type TrashItem struct {
	ID             int64
	Kind           string
	Name           string
	OriginalFolder string
	Metadata       string
	TrashedAt      string
	NoteCount      int
	NoteIDs        []int64
}

// isAppDataPath reports whether a slash path of the files folder is app data
// that is never a note: .logbook and the trash.
func isAppDataPath(relSlash string) bool {
	for _, folder := range []string{".logbook", TrashFolder} {
		if relSlash == folder || strings.HasPrefix(relSlash, folder+"/") {
			return true
		}
	}
	return false
}

func trashItemFolder(itemID int64) string {
	return path.Join(TrashFolder, strconv.FormatInt(itemID, 10))
}

// trashItemPath returns the full path of a trash item's folder without
// following symlinks, and refuses a trash folder that is itself a symlink.
func trashItemPath(filesDir string, itemID int64) (string, error) {
	root, err := filepath.EvalSymlinks(filepath.Clean(filesDir))
	if err != nil {
		return "", fmt.Errorf("resolve files folder: %w", err)
	}
	trashRoot := filepath.Join(root, TrashFolder)
	if info, err := os.Lstat(trashRoot); err == nil && info.Mode()&os.ModeSymlink != 0 {
		return "", fmt.Errorf("the trash folder must not be a symlink")
	} else if err != nil && !os.IsNotExist(err) {
		return "", fmt.Errorf("inspect trash folder: %w", err)
	}
	return filepath.Join(trashRoot, strconv.FormatInt(itemID, 10)), nil
}

// newTrashItemDir creates the empty folder of a new trash item. A folder left
// by an interrupted run (files moved, database rolled back, so SQLite hands
// out the same id again) is never reused and never deleted: it is set aside
// under a unique name first, so it cannot block the trash or be overwritten.
func newTrashItemDir(filesDir string, itemID int64) (string, error) {
	full, err := trashItemPath(filesDir, itemID)
	if err != nil {
		return "", err
	}
	if err := os.MkdirAll(filepath.Dir(full), 0o700); err != nil {
		return "", fmt.Errorf("create trash folder: %w", err)
	}
	err = os.Mkdir(full, 0o700)
	if errors.Is(err, os.ErrExist) {
		if err := setAsideInterruptedTrashDir(full); err != nil {
			return "", err
		}
		err = os.Mkdir(full, 0o700)
	}
	if err != nil {
		return "", fmt.Errorf("create trash item folder: %w", err)
	}
	return full, nil
}

// setAsideInterruptedTrashDir renames whatever sits at a new trash item's
// path to <id>-interrupted-<unixnano>. A symlink is renamed as a link.
func setAsideInterruptedTrashDir(full string) error {
	aside := fmt.Sprintf("%s-interrupted-%d", full, time.Now().UnixNano())
	if _, err := os.Lstat(aside); err == nil {
		return fmt.Errorf("set aside interrupted trash folder: %q already exists", filepath.Base(aside))
	}
	if err := os.Rename(full, aside); err != nil {
		return fmt.Errorf("set aside interrupted trash folder: %w", err)
	}
	return nil
}

// removeTrashItemDir deletes a trash item's folder for good. A symlink is
// removed as a link: nothing it points to is touched.
func removeTrashItemDir(filesDir string, itemID int64) error {
	full, err := trashItemPath(filesDir, itemID)
	if err != nil {
		return err
	}
	info, err := os.Lstat(full)
	if os.IsNotExist(err) {
		return nil
	}
	if err != nil {
		return fmt.Errorf("inspect trash item folder: %w", err)
	}
	if !info.IsDir() {
		return os.Remove(full)
	}
	if err := os.RemoveAll(full); err != nil {
		return fmt.Errorf("delete trash item files: %w", err)
	}
	return nil
}

// TrashNote moves a note into the trash: its file goes to .trash/<item>/ and
// the note leaves every list, but its row, flashcards, summary and quizzes
// stay until the item is restored or deleted forever.
func (s *Service) TrashNote(id int64, at time.Time) (TrashItem, error) {
	s.saveMu.Lock()
	defer s.saveMu.Unlock()
	s.pathMu.Lock()
	defer s.pathMu.Unlock()

	current, metadata, err := s.currentWorkspace()
	if err != nil {
		return TrashItem{}, err
	}
	repo := newRepository(current.DB())
	note, err := repo.get(id)
	if err != nil {
		return TrashItem{}, err
	}
	if itemID, err := repo.trashItemOf(id); err != nil {
		return TrashItem{}, err
	} else if itemID != 0 {
		return TrashItem{}, fmt.Errorf("%w: note %d", ErrInTrash, id)
	}

	tx, err := current.DB().Begin()
	if err != nil {
		return TrashItem{}, fmt.Errorf("begin trash: %w", err)
	}
	defer tx.Rollback()
	txRepo := newRepository(tx)
	sourceRelative := filepath.ToSlash(note.SourcePath)
	folder := strings.TrimPrefix(path.Dir(sourceRelative), ".")
	if sourceRelative == "" {
		folder = ""
	}
	itemID, err := txRepo.insertTrashItem(TrashKindNote, note.Title, folder, "", at)
	if err != nil {
		return TrashItem{}, err
	}
	itemDir, err := newTrashItemDir(metadata.FilesPath, itemID)
	if err != nil {
		return TrashItem{}, err
	}
	undo := func() error { return os.Remove(itemDir) }
	newPath := note.SourcePath
	if moved, movedFull, sourceFull, err := moveNoteFileInto(metadata.FilesPath, sourceRelative, itemID); err != nil {
		return TrashItem{}, recoverMutation(err, undo())
	} else if moved != "" {
		newPath = moved
		if movedFull != "" {
			undo = func() error {
				return errors.Join(os.Rename(movedFull, sourceFull), os.Remove(itemDir))
			}
		}
	}
	if err := txRepo.trashNote(id, itemID, newPath); err != nil {
		return TrashItem{}, recoverMutation(err, undo())
	}
	item, err := txRepo.trashItem(itemID)
	if err != nil {
		return TrashItem{}, recoverMutation(err, undo())
	}
	if err := tx.Commit(); err != nil {
		return TrashItem{}, recoverMutation(err, undo())
	}
	s.changed()
	return item, nil
}

// moveNoteFileInto moves a note's file into a trash item's folder. A note
// whose file is already missing moves nothing, but its path still moves under
// the trash item (movedFull is then empty): it lets go of its live path, so a
// new file there is never read as the trashed note's text.
func moveNoteFileInto(filesDir string, sourceRelative string, itemID int64) (moved string, movedFull string, sourceFull string, err error) {
	if sourceRelative == "" {
		return "", "", "", nil
	}
	sourceFull, err = validateVaultPath(filesDir, filepath.FromSlash(sourceRelative))
	if err != nil {
		return "", "", "", fmt.Errorf("safe vault path: %w", err)
	}
	moved = path.Join(trashItemFolder(itemID), path.Base(sourceRelative))
	info, err := os.Lstat(sourceFull)
	if os.IsNotExist(err) {
		return moved, "", "", nil
	}
	if err != nil {
		return "", "", "", fmt.Errorf("inspect note file: %w", err)
	}
	if !info.Mode().IsRegular() {
		return "", "", "", fmt.Errorf("note file cannot be moved: not a regular file")
	}
	movedFull, err = prepareMarkdownPath(filesDir, filepath.FromSlash(moved))
	if err != nil {
		return "", "", "", err
	}
	if _, err := os.Lstat(movedFull); err == nil {
		return "", "", "", fmt.Errorf("trash destination already exists")
	}
	if err := os.Rename(sourceFull, movedFull); err != nil {
		return "", "", "", fmt.Errorf("move note file to trash: %w", err)
	}
	return moved, movedFull, sourceFull, nil
}

// TrashFolder moves a whole folder of the files folder, with every file in
// it, into the trash as one item. metadata is stored with the item as given.
func (s *Service) TrashFolder(folder string, name string, metadata string, at time.Time) (TrashItem, error) {
	s.saveMu.Lock()
	defer s.saveMu.Unlock()
	s.pathMu.Lock()
	defer s.pathMu.Unlock()

	current, workspaceMetadata, err := s.currentWorkspace()
	if err != nil {
		return TrashItem{}, err
	}
	filesDir := workspaceMetadata.FilesPath
	if folder == "" {
		return TrashItem{}, fmt.Errorf("a folder name is required")
	}
	folderFull, err := ResolveFolder(filesDir, folder)
	if err != nil {
		return TrashItem{}, err
	}
	info, err := os.Lstat(folderFull)
	if err != nil {
		return TrashItem{}, fmt.Errorf("folder cannot be moved to the trash: %w", err)
	}
	if !info.IsDir() {
		return TrashItem{}, fmt.Errorf("folder cannot be moved to the trash: %q is not a folder", folder)
	}

	tx, err := current.DB().Begin()
	if err != nil {
		return TrashItem{}, fmt.Errorf("begin trash: %w", err)
	}
	defer tx.Rollback()
	txRepo := newRepository(tx)
	itemID, err := txRepo.insertTrashItem(TrashKindNotebook, name, folder, metadata, at)
	if err != nil {
		return TrashItem{}, err
	}
	itemDir, err := newTrashItemDir(filesDir, itemID)
	if err != nil {
		return TrashItem{}, err
	}
	trashedRelative := path.Join(trashItemFolder(itemID), path.Base(filepath.ToSlash(folder)))
	trashedFull := filepath.Join(itemDir, filepath.Base(folderFull))
	if err := os.Rename(folderFull, trashedFull); err != nil {
		return TrashItem{}, recoverMutation(fmt.Errorf("move folder to trash: %w", err), os.Remove(itemDir))
	}
	undo := func() error { return errors.Join(os.Rename(trashedFull, folderFull), os.Remove(itemDir)) }
	if err := txRepo.trashFolder(filepath.ToSlash(folder), trashedRelative, itemID); err != nil {
		return TrashItem{}, recoverMutation(err, undo())
	}
	item, err := txRepo.trashItem(itemID)
	if err != nil {
		return TrashItem{}, recoverMutation(err, undo())
	}
	if err := tx.Commit(); err != nil {
		return TrashItem{}, recoverMutation(err, undo())
	}
	s.changed()
	return item, nil
}

// TrashItems lists the trash, the most recently deleted first.
func (s *Service) TrashItems() ([]TrashItem, error) {
	current, _, err := s.currentWorkspace()
	if err != nil {
		return nil, err
	}
	return newRepository(current.DB()).trashItems()
}

// TrashItem returns one item of the trash.
func (s *Service) TrashItem(itemID int64) (TrashItem, error) {
	current, _, err := s.currentWorkspace()
	if err != nil {
		return TrashItem{}, err
	}
	return newRepository(current.DB()).trashItem(itemID)
}

// PurgeTrashBefore deletes forever the items deleted before cutoff. It works
// on the workspace that is current when it starts, to the end: an id listed
// there is never looked up in a workspace opened since, where it may name a
// fresh item. Each item is checked again inside the transaction that deletes
// it, so an item restored meanwhile is skipped. If the workspace is closed
// midway, the remaining deletions fail and wait for the next purge.
func (s *Service) PurgeTrashBefore(cutoff time.Time) (int, error) {
	current, metadata, err := s.currentWorkspace()
	if err != nil {
		return 0, err
	}
	expired, err := newRepository(current.DB()).trashItemsBefore(cutoff)
	if err != nil {
		return 0, err
	}
	purged := 0
	for _, itemID := range expired {
		deleted, err := s.purgeExpiredTrashItem(current.DB(), metadata.FilesPath, itemID, cutoff)
		if err != nil {
			return purged, err
		}
		if deleted {
			purged++
		}
	}
	return purged, nil
}

func (s *Service) purgeExpiredTrashItem(db *sql.DB, filesDir string, itemID int64, cutoff time.Time) (bool, error) {
	s.saveMu.Lock()
	defer s.saveMu.Unlock()
	s.pathMu.Lock()
	defer s.pathMu.Unlock()

	return s.deleteTrashItemOn(db, filesDir, itemID, func(repo *repository) (bool, error) {
		return repo.trashItemExpired(itemID, cutoff)
	})
}

// deleteTrashItemOn deletes a trash item forever on one workspace's database
// and files folder, when shouldDelete agrees inside the deleting transaction.
// The files go first: when they cannot be removed (a locked file, a read-only
// folder) the item stays in the trash, so the deletion can be retried. The
// caller holds saveMu and pathMu.
func (s *Service) deleteTrashItemOn(db *sql.DB, filesDir string, itemID int64, shouldDelete func(*repository) (bool, error)) (bool, error) {
	tx, err := db.Begin()
	if err != nil {
		return false, fmt.Errorf("begin delete forever: %w", err)
	}
	defer tx.Rollback()
	txRepo := newRepository(tx)
	if ok, err := shouldDelete(txRepo); err != nil || !ok {
		return false, err
	}
	if err := removeTrashItemDir(filesDir, itemID); err != nil {
		return false, err
	}
	if err := txRepo.purgeTrashItem(itemID); err != nil {
		return false, err
	}
	if err := tx.Commit(); err != nil {
		return false, fmt.Errorf("commit delete forever: %w", err)
	}
	s.changed()
	return true, nil
}

// RestoreNote brings a trashed note back to the folder it was in. When that
// folder is gone (deleted, renamed or itself in the trash) the note becomes a
// loose note. A file already at the destination is never replaced.
func (s *Service) RestoreNote(itemID int64) (Note, error) {
	s.saveMu.Lock()
	defer s.saveMu.Unlock()
	s.pathMu.Lock()
	defer s.pathMu.Unlock()

	current, metadata, err := s.currentWorkspace()
	if err != nil {
		return Note{}, err
	}
	filesDir := metadata.FilesPath
	repo := newRepository(current.DB())
	item, err := repo.trashItem(itemID)
	if err != nil {
		return Note{}, err
	}
	if item.Kind != TrashKindNote || len(item.NoteIDs) != 1 {
		return Note{}, fmt.Errorf("trash item %d is not a note", itemID)
	}
	note, err := repo.get(item.NoteIDs[0])
	if err != nil {
		return Note{}, err
	}

	newPath := note.SourcePath
	undo := func() error { return nil }
	sourceRelative := filepath.ToSlash(note.SourcePath)
	if strings.HasPrefix(sourceRelative, trashItemFolder(itemID)+"/") {
		sourceFull, err := validateVaultPath(filesDir, filepath.FromSlash(sourceRelative))
		if err != nil {
			return Note{}, fmt.Errorf("safe vault path: %w", err)
		}
		destRelative, err := freePath(repo, filesDir, path.Join(restoreFolder(filesDir, item.OriginalFolder), path.Base(sourceRelative)))
		if err != nil {
			return Note{}, err
		}
		if _, err := os.Lstat(sourceFull); os.IsNotExist(err) {
			// The file was already missing when the note was trashed: it
			// comes back at a free path, still missing, never at a path
			// another file has taken since.
			newPath = destRelative
		} else if err == nil {
			destFull, err := prepareMarkdownPath(filesDir, filepath.FromSlash(destRelative))
			if err != nil {
				return Note{}, err
			}
			if err := os.Rename(sourceFull, destFull); err != nil {
				return Note{}, fmt.Errorf("restore note file: %w", err)
			}
			newPath = destRelative
			undo = func() error { return os.Rename(destFull, sourceFull) }
		} else {
			return Note{}, fmt.Errorf("inspect trashed note file: %w", err)
		}
	}

	tx, err := current.DB().Begin()
	if err != nil {
		return Note{}, recoverMutation(err, undo())
	}
	defer tx.Rollback()
	txRepo := newRepository(tx)
	if err := txRepo.restoreNote(note.ID, newPath); err != nil {
		return Note{}, recoverMutation(err, undo())
	}
	if err := txRepo.deleteTrashItem(itemID); err != nil {
		return Note{}, recoverMutation(err, undo())
	}
	if err := tx.Commit(); err != nil {
		return Note{}, recoverMutation(err, undo())
	}
	removeEmptyTrashItemDir(filesDir, itemID)
	s.changed()
	return repo.get(note.ID)
}

// restoreFolder returns folder when it is still a real folder of the files
// folder, and the root (Loose notes) otherwise.
func restoreFolder(filesDir string, folder string) string {
	if folder == "" {
		return ""
	}
	full, err := ResolveFolder(filesDir, folder)
	if err != nil {
		return ""
	}
	info, err := os.Lstat(full)
	if err != nil || !info.IsDir() {
		return ""
	}
	return folder
}

// removeEmptyTrashItemDir tidies the folder of a restored item. It only ever
// removes empty folders; anything left inside stays.
func removeEmptyTrashItemDir(filesDir string, itemID int64) {
	full, err := trashItemPath(filesDir, itemID)
	if err != nil {
		return
	}
	if info, err := os.Lstat(full); err == nil && info.IsDir() {
		_, _ = removeEmptyTree(full)
	}
}

// RestoreFolder brings a trashed folder back as folder, with every file it
// held. It refuses a destination that already exists; the caller picks a free
// name.
func (s *Service) RestoreFolder(itemID int64, folder string) error {
	s.saveMu.Lock()
	defer s.saveMu.Unlock()
	s.pathMu.Lock()
	defer s.pathMu.Unlock()

	current, metadata, err := s.currentWorkspace()
	if err != nil {
		return err
	}
	filesDir := metadata.FilesPath
	repo := newRepository(current.DB())
	item, err := repo.trashItem(itemID)
	if err != nil {
		return err
	}
	if item.Kind != TrashKindNotebook {
		return fmt.Errorf("trash item %d is not a notebook", itemID)
	}
	if folder == "" {
		return fmt.Errorf("a folder name is required")
	}
	destFull, err := ResolveFolder(filesDir, folder)
	if err != nil {
		return err
	}
	if _, err := os.Lstat(destFull); err == nil {
		return ErrFolderExists
	} else if !os.IsNotExist(err) {
		return fmt.Errorf("inspect restore destination: %w", err)
	}
	itemDir, err := trashItemPath(filesDir, itemID)
	if err != nil {
		return err
	}
	trashedRelative := path.Join(trashItemFolder(itemID), path.Base(item.OriginalFolder))
	trashedFull := filepath.Join(itemDir, path.Base(item.OriginalFolder))
	info, err := os.Lstat(trashedFull)
	if err != nil {
		return fmt.Errorf("trashed folder cannot be restored: %w", err)
	}
	if !info.IsDir() {
		return fmt.Errorf("trashed folder cannot be restored: not a folder")
	}
	if err := os.MkdirAll(filepath.Dir(destFull), 0o700); err != nil {
		return fmt.Errorf("create parent folder: %w", err)
	}
	if err := os.Rename(trashedFull, destFull); err != nil {
		return fmt.Errorf("restore folder: %w", err)
	}
	undo := func() error { return os.Rename(destFull, trashedFull) }

	tx, err := current.DB().Begin()
	if err != nil {
		return recoverMutation(err, undo())
	}
	defer tx.Rollback()
	txRepo := newRepository(tx)
	if err := txRepo.restoreFolder(itemID, trashedRelative, filepath.ToSlash(folder)); err != nil {
		return recoverMutation(err, undo())
	}
	if err := txRepo.deleteTrashItem(itemID); err != nil {
		return recoverMutation(err, undo())
	}
	if err := tx.Commit(); err != nil {
		return recoverMutation(err, undo())
	}
	removeEmptyTrashItemDir(filesDir, itemID)
	s.changed()
	return nil
}

// DeleteTrashItem deletes a trash item forever: its notes, with their
// flashcards, summaries and quizzes, and every file in its trash folder. When
// the files cannot be removed the item stays in the trash.
func (s *Service) DeleteTrashItem(itemID int64) error {
	s.saveMu.Lock()
	defer s.saveMu.Unlock()
	s.pathMu.Lock()
	defer s.pathMu.Unlock()

	current, metadata, err := s.currentWorkspace()
	if err != nil {
		return err
	}
	_, err = s.deleteTrashItemOn(current.DB(), metadata.FilesPath, itemID, func(repo *repository) (bool, error) {
		_, err := repo.trashItem(itemID)
		return err == nil, err
	})
	return err
}
