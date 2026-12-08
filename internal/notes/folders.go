package notes

import (
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path"
	"path/filepath"
	"strings"

	"logbook/internal/platform"
)

// ErrFolderExists is returned when a folder cannot take a name that is in use.
var ErrFolderExists = errors.New("a folder with this name already exists")

// NotePath is where a note's Markdown file lives, relative to the files folder.
type NotePath struct {
	ID         int64
	SourcePath string
}

// ResolveFolder checks that folder is a plain relative folder inside the
// files folder and returns its full path. The empty string is the root.
// Hidden components (".logbook" among them), traversal, rooted paths and
// folders that resolve outside through a symlink are rejected.
func ResolveFolder(filesDir string, folder string) (string, error) {
	if folder == "" {
		return filepath.Clean(filesDir), nil
	}
	if strings.ContainsRune(folder, 0) {
		return "", fmt.Errorf("folder %q is not a relative folder name", folder)
	}
	// Rooted and drive-qualified paths are refused by validateVaultPath, by
	// the rules of the running system; a folder made on Linux may hold ":".
	for _, part := range strings.Split(filepath.ToSlash(folder), "/") {
		if part == "" || part == "." || part == ".." || strings.HasPrefix(part, ".") {
			return "", fmt.Errorf("folder %q has an unsafe component", folder)
		}
	}
	full, err := validateVaultPath(filesDir, filepath.FromSlash(folder))
	if err != nil {
		return "", fmt.Errorf("safe folder path: %w", err)
	}
	return full, nil
}

// CreateIn creates a manual note whose file lives in folder.
func (s *Service) CreateIn(title string, body string, folder string) (Note, error) {
	return s.createWithSource(title, body, "manual", folder)
}

// Paths lists every note with its file path, without loading note bodies.
func (s *Service) Paths() ([]NotePath, error) {
	current, _, err := s.currentWorkspace()
	if err != nil {
		return nil, err
	}
	return newRepository(current.DB()).paths()
}

// FreePath returns relativePath, or the same name with a number before the
// extension, so that it is neither a file on disk nor the path of a note.
func (s *Service) FreePath(relativePath string) (string, error) {
	current, metadata, err := s.currentWorkspace()
	if err != nil {
		return "", err
	}
	return freePath(newRepository(current.DB()), metadata.FilesPath, filepath.ToSlash(relativePath))
}

func freePath(repo *repository, filesDir string, relativePath string) (string, error) {
	ext := path.Ext(relativePath)
	stem := strings.TrimSuffix(relativePath, ext)
	candidate := relativePath
	for n := 2; n < 10000; n++ {
		taken, err := pathTaken(repo, filesDir, candidate)
		if err != nil {
			return "", err
		}
		if !taken {
			return candidate, nil
		}
		candidate = fmt.Sprintf("%s %d%s", stem, n, ext)
	}
	return "", fmt.Errorf("no free file name for %q", relativePath)
}

func pathTaken(repo *repository, filesDir string, relativePath string) (bool, error) {
	full, err := validateVaultPath(filesDir, filepath.FromSlash(relativePath))
	if err != nil {
		return false, err
	}
	if _, err := os.Lstat(full); err == nil {
		return true, nil
	} else if !os.IsNotExist(err) {
		return false, fmt.Errorf("inspect destination: %w", err)
	}
	_, found, err := repo.findBySourcePath(relativePath)
	return found, err
}

// MoveToFolder moves a note's Markdown file into folder, keeping its file
// name. A file already at the destination is never replaced: the moved file
// gets a numbered name instead.
func (s *Service) MoveToFolder(id int64, folder string) (Note, error) {
	s.saveMu.Lock()
	defer s.saveMu.Unlock()
	s.pathMu.Lock()
	defer s.pathMu.Unlock()

	current, metadata, err := s.currentWorkspace()
	if err != nil {
		return Note{}, err
	}
	if _, err := ResolveFolder(metadata.FilesPath, folder); err != nil {
		return Note{}, err
	}
	repo := newRepository(current.DB())
	note, err := repo.get(id)
	if err != nil {
		return Note{}, err
	}
	if note.SourcePath == "" {
		return Note{}, fmt.Errorf("note %d has no Markdown file to move", id)
	}
	sourceRelative := filepath.ToSlash(note.SourcePath)
	if path.Dir(sourceRelative) == folderOrDot(folder) {
		return note, nil
	}
	sourceFull, err := validateVaultPath(metadata.FilesPath, note.SourcePath)
	if err != nil {
		return Note{}, fmt.Errorf("safe vault path: %w", err)
	}
	info, err := os.Lstat(sourceFull)
	if err != nil {
		return Note{}, fmt.Errorf("note file cannot be moved: %w", err)
	}
	if !info.Mode().IsRegular() {
		return Note{}, fmt.Errorf("note file cannot be moved: not a regular file")
	}

	destRelative, destFull, err := moveToFreePath(repo, metadata.FilesPath, sourceFull, path.Join(folder, path.Base(sourceRelative)))
	if err != nil {
		return Note{}, err
	}
	if err := repo.movePath(id, destRelative); err != nil {
		return Note{}, recoverMutation(err, renameNoReplace(destFull, sourceFull))
	}
	return repo.get(id)
}

// renameNoReplace is platform.RenameNoReplace; tests swap it to make a file
// appear at the destination at the worst moment.
var renameNoReplace = platform.RenameNoReplace

// moveToFreePath moves sourceFull to the first free numbered variant of
// wanted. A file that appears at the chosen name after the check is never
// replaced: the move fails there and the next free name is tried.
func moveToFreePath(repo *repository, filesDir string, sourceFull string, wanted string) (string, string, error) {
	const attempts = 20
	for range attempts {
		destRelative, err := freePath(repo, filesDir, wanted)
		if err != nil {
			return "", "", err
		}
		destFull, err := prepareMarkdownPath(filesDir, filepath.FromSlash(destRelative))
		if err != nil {
			return "", "", err
		}
		err = renameNoReplace(sourceFull, destFull)
		if err == nil {
			return destRelative, destFull, nil
		}
		if !errors.Is(err, fs.ErrExist) {
			return "", "", fmt.Errorf("move note file: %w", err)
		}
	}
	return "", "", fmt.Errorf("move note file: no free name for %q", wanted)
}

func folderOrDot(folder string) string {
	if folder == "" {
		return "."
	}
	return folder
}

// RenameFolder renames a folder of the files folder and rewrites the paths of
// the notes inside it. It refuses a destination that already exists.
func (s *Service) RenameFolder(oldFolder string, newFolder string) error {
	s.saveMu.Lock()
	defer s.saveMu.Unlock()
	s.pathMu.Lock()
	defer s.pathMu.Unlock()

	current, metadata, err := s.currentWorkspace()
	if err != nil {
		return err
	}
	if oldFolder == "" || newFolder == "" {
		return fmt.Errorf("a folder name is required")
	}
	oldFull, err := ResolveFolder(metadata.FilesPath, oldFolder)
	if err != nil {
		return err
	}
	newFull, err := ResolveFolder(metadata.FilesPath, newFolder)
	if err != nil {
		return err
	}
	oldInfo, err := os.Lstat(oldFull)
	if err != nil {
		return fmt.Errorf("folder cannot be renamed: %w", err)
	}
	if !oldInfo.IsDir() {
		return fmt.Errorf("folder cannot be renamed: %q is not a folder", oldFolder)
	}
	if newInfo, err := os.Lstat(newFull); err == nil {
		// A change of letter case only is the same folder on a
		// case-insensitive filesystem, and is allowed.
		if !os.SameFile(oldInfo, newInfo) {
			return ErrFolderExists
		}
	} else if !os.IsNotExist(err) {
		return fmt.Errorf("inspect new folder name: %w", err)
	}
	if err := os.MkdirAll(filepath.Dir(newFull), 0o700); err != nil {
		return fmt.Errorf("create parent folder: %w", err)
	}
	if err := os.Rename(oldFull, newFull); err != nil {
		return fmt.Errorf("rename folder: %w", err)
	}
	if err := newRepository(current.DB()).moveFolder(oldFolder, newFolder); err != nil {
		return recoverMutation(err, os.Rename(newFull, oldFull))
	}
	return nil
}

// RemoveEmptyFolder removes folder when it holds nothing but empty folders.
// It reports false, and removes nothing, when any file is left inside.
func (s *Service) RemoveEmptyFolder(folder string) (bool, error) {
	s.pathMu.Lock()
	defer s.pathMu.Unlock()

	_, metadata, err := s.currentWorkspace()
	if err != nil {
		return false, err
	}
	if folder == "" {
		return false, fmt.Errorf("a folder name is required")
	}
	full, err := ResolveFolder(metadata.FilesPath, folder)
	if err != nil {
		return false, err
	}
	info, err := os.Lstat(full)
	if os.IsNotExist(err) {
		return true, nil
	}
	if err != nil {
		return false, fmt.Errorf("inspect folder: %w", err)
	}
	if !info.IsDir() {
		return false, nil
	}
	return removeEmptyTree(full)
}

// removeEmptyTree deletes dir bottom-up with os.Remove, which fails on
// anything that is not an empty directory, so a file can never be deleted.
func removeEmptyTree(dir string) (bool, error) {
	entries, err := os.ReadDir(dir)
	if err != nil {
		return false, fmt.Errorf("read folder: %w", err)
	}
	empty := true
	for _, entry := range entries {
		if !entry.IsDir() || entry.Type()&os.ModeSymlink != 0 {
			empty = false
			continue
		}
		removed, err := removeEmptyTree(filepath.Join(dir, entry.Name()))
		if err != nil {
			return false, err
		}
		empty = empty && removed
	}
	if !empty {
		return false, nil
	}
	if err := os.Remove(dir); err != nil {
		return false, fmt.Errorf("remove empty folder: %w", err)
	}
	return true, nil
}
