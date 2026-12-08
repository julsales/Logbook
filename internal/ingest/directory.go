package ingest

import (
	"context"
	"errors"
	"fmt"
	"os"
	"path"
	"path/filepath"
	"slices"
	"strings"

	"logbook/internal/notebooks"
	"logbook/internal/platform"
)

// DirectoryMode says how an imported folder becomes notebooks.
type DirectoryMode string

const (
	// OneNotebook turns the folder into one notebook; its subfolders are
	// the sections.
	OneNotebook DirectoryMode = "single"
	// NotebookPerFolder turns each subfolder into a notebook; the notes at
	// the top of the folder become loose notes.
	NotebookPerFolder DirectoryMode = "per-folder"
)

const (
	SkippedUnreadable = "Couldn't be read"
	SkippedNotANote   = "Not a note"

	fallbackNotebookName = "Imported notes"
	// maxListedSkipped bounds the list sent to the interface. SkippedCount
	// still counts every file.
	maxListedSkipped = 200
)

// PlannedNotebook is a source folder and the notebook name it would get.
// The name differs from the folder when that notebook already exists.
type PlannedNotebook struct {
	Folder string `json:"folder"`
	Name   string `json:"name"`
}

// DirectoryPlan describes a folder before it is imported.
type DirectoryPlan struct {
	Name       string            `json:"name"`
	Notes      int               `json:"notes"`
	Folders    int               `json:"folders"`
	LooseNotes int               `json:"looseNotes"`
	Single     PlannedNotebook   `json:"single"`
	PerFolder  []PlannedNotebook `json:"perFolder"`
}

type SkippedFile struct {
	Path   string `json:"path"`
	Reason string `json:"reason"`
}

// DirectoryResult is what a folder import did, also when it was stopped.
type DirectoryResult struct {
	Imported     int           `json:"imported"`
	Total        int           `json:"total"`
	Notebooks    []string      `json:"notebooks"`
	LooseNotes   int           `json:"looseNotes"`
	Skipped      []SkippedFile `json:"skipped"`
	SkippedCount int           `json:"skippedCount"`
}

func (r *DirectoryResult) skip(relative string, reason string) {
	r.SkippedCount++
	if len(r.Skipped) < maxListedSkipped {
		r.Skipped = append(r.Skipped, SkippedFile{Path: relative, Reason: reason})
	}
}

type directoryListing struct {
	// markdown and others are slash-separated paths relative to the folder.
	markdown []string
	others   []string
}

func (s *Service) ImportDirectory(sourceDir string, emit func(Progress)) (int, error) {
	return s.ImportDirectoryContext(context.Background(), sourceDir, emit)
}

// ImportDirectoryContext imports a folder as one notebook and returns how
// many notes it imported.
func (s *Service) ImportDirectoryContext(ctx context.Context, sourceDir string, emit func(Progress)) (int, error) {
	result, err := s.ImportDirectoryAs(ctx, sourceDir, OneNotebook, emit)
	return result.Imported, err
}

// ScanDirectory counts what a folder import would bring in, and names the
// notebooks it would create. It changes nothing.
func (s *Service) ScanDirectory(sourceDir string) (DirectoryPlan, error) {
	checkedDir, err := s.checkDirectorySource(sourceDir)
	if err != nil {
		return DirectoryPlan{}, err
	}
	listing, err := listDirectory(checkedDir)
	if err != nil {
		return DirectoryPlan{}, err
	}
	rootName := filepath.Base(filepath.Clean(sourceDir))
	plan := DirectoryPlan{Name: rootName, Notes: len(listing.markdown), PerFolder: []PlannedNotebook{}}
	single, err := s.plannedName(rootName)
	if err != nil {
		return DirectoryPlan{}, err
	}
	plan.Single = PlannedNotebook{Folder: rootName, Name: single}

	folders := map[string]bool{}
	var topFolders []string
	for _, relative := range listing.markdown {
		dir := path.Dir(relative)
		if dir == "." {
			plan.LooseNotes++
			continue
		}
		folders[dir] = true
		top, _, _ := strings.Cut(relative, "/")
		if !slices.Contains(topFolders, top) {
			topFolders = append(topFolders, top)
		}
	}
	plan.Folders = len(folders)
	for _, top := range topFolders {
		name, err := s.plannedName(top)
		if err != nil {
			return DirectoryPlan{}, err
		}
		plan.PerFolder = append(plan.PerFolder, PlannedNotebook{Folder: top, Name: name})
	}
	return plan, nil
}

// plannedName is the notebook name a source folder would get today.
func (s *Service) plannedName(folder string) (string, error) {
	name, err := s.shelf.AvailableName(folder)
	if errors.Is(err, notebooks.ErrInvalidName) {
		return s.shelf.AvailableName(fallbackNotebookName)
	}
	return name, err
}

// ImportDirectoryAs copies the Markdown notes of a folder into new
// notebooks. It never writes into an existing notebook: a repeated name gets
// a number. Files that cannot be read are skipped and reported, and stopping
// through ctx keeps the notes already imported.
func (s *Service) ImportDirectoryAs(ctx context.Context, sourceDir string, mode DirectoryMode, emit func(Progress)) (DirectoryResult, error) {
	result := DirectoryResult{Notebooks: []string{}, Skipped: []SkippedFile{}}
	if mode != OneNotebook && mode != NotebookPerFolder {
		return result, fmt.Errorf("unknown folder import mode %q", mode)
	}
	checkedDir, err := s.checkDirectorySource(sourceDir)
	if err != nil {
		return result, err
	}
	listing, err := listDirectory(checkedDir)
	if err != nil {
		return result, err
	}
	result.Total = len(listing.markdown)
	for _, relative := range listing.others {
		result.skip(relative, SkippedNotANote)
	}

	placer := &directoryPlacer{service: s, mode: mode, rootName: filepath.Base(filepath.Clean(sourceDir)), created: map[string]string{}, result: &result}
	for index, relative := range listing.markdown {
		if err := ctx.Err(); err != nil {
			return result, err
		}
		if emit != nil {
			emit(Progress{Current: index + 1, CurrentFile: relative, Kind: "obsidian", Total: len(listing.markdown)})
		}
		sourcePath := filepath.Join(checkedDir, filepath.FromSlash(relative))
		body, readErr := readImportFile(sourcePath)
		if readErr != nil {
			result.skip(relative, SkippedUnreadable)
			continue
		}
		destination, err := placer.destination(relative)
		if err != nil {
			return result, err
		}
		if _, err := s.notes.CreateImportedWithPath(deriveTitle(sourcePath), string(body), "obsidian", destination); err != nil {
			return result, err
		}
		if err := s.recordImport("obsidian-note", relative); err != nil {
			return result, err
		}
		result.Imported++
	}
	return result, nil
}

// checkDirectorySource validates the folder, refuses a symlinked one or one
// that overlaps the workspace's own files folder, and returns the absolute
// path the import must walk and read from.
func (s *Service) checkDirectorySource(sourceDir string) (string, error) {
	resolvedSourceDir, err := validateImportPath(sourceDir)
	if err != nil {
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
	resolvedFilesDir, err := filepath.EvalSymlinks(metadata.FilesPath)
	if err != nil {
		resolvedFilesDir = metadata.FilesPath
	}
	separator := string(filepath.Separator)
	if strings.HasPrefix(resolvedSourceDir+separator, resolvedFilesDir+separator) ||
		strings.HasPrefix(resolvedFilesDir+separator, resolvedSourceDir+separator) {
		return "", fmt.Errorf("import source must not overlap with workspace files directory")
	}
	return resolvedSourceDir, nil
}

// directoryPlacer decides where each imported note goes, creating a notebook
// the first time one of its notes arrives so a stopped import leaves no empty
// notebooks.
type directoryPlacer struct {
	service  *Service
	mode     DirectoryMode
	rootName string
	created  map[string]string
	result   *DirectoryResult
}

func (p *directoryPlacer) destination(relative string) (string, error) {
	if p.mode == OneNotebook {
		notebook, err := p.notebook(p.rootName)
		if err != nil {
			return "", err
		}
		return path.Join(notebook, relative), nil
	}
	top, rest, nested := strings.Cut(relative, "/")
	if !nested {
		free, err := p.service.notes.FreePath(relative)
		if err != nil {
			return "", err
		}
		p.result.LooseNotes++
		return free, nil
	}
	notebook, err := p.notebook(top)
	if err != nil {
		return "", err
	}
	return path.Join(notebook, rest), nil
}

func (p *directoryPlacer) notebook(folder string) (string, error) {
	if name, ok := p.created[folder]; ok {
		return name, nil
	}
	created, err := p.service.shelf.Create(folder, "")
	if errors.Is(err, notebooks.ErrInvalidName) {
		created, err = p.service.shelf.Create(fallbackNotebookName, "")
	}
	if err != nil {
		return "", err
	}
	p.created[folder] = created.Name
	p.result.Notebooks = append(p.result.Notebooks, created.Name)
	return created.Name, nil
}

func collectMarkdownFiles(sourceDir string) ([]string, error) {
	listing, err := listDirectory(sourceDir)
	if err != nil {
		return nil, err
	}
	files := make([]string, 0, len(listing.markdown))
	for _, relative := range listing.markdown {
		files = append(files, filepath.Join(sourceDir, filepath.FromSlash(relative)))
	}
	return files, nil
}

// listDirectory walks a folder without following symlinks. Hidden files and
// folders (".obsidian", ".trash", ".git") are app data of other tools, not
// notes, and are left out entirely.
func listDirectory(sourceDir string) (directoryListing, error) {
	var listing directoryListing
	err := filepath.WalkDir(sourceDir, func(current string, entry os.DirEntry, walkErr error) error {
		if walkErr != nil {
			return walkErr
		}
		if current == sourceDir {
			return nil
		}
		hidden := strings.HasPrefix(entry.Name(), ".")
		if platform.IsSymlinkOrReparse(current, entry) || hidden {
			if entry.IsDir() {
				return filepath.SkipDir
			}
			return nil
		}
		if entry.IsDir() {
			return nil
		}
		relative, err := filepath.Rel(sourceDir, current)
		if err != nil {
			return fmt.Errorf("compute vault-relative path: %w", err)
		}
		relative = filepath.ToSlash(relative)
		ext := strings.ToLower(filepath.Ext(current))
		if ext == ".md" || ext == ".markdown" {
			listing.markdown = append(listing.markdown, relative)
		} else {
			listing.others = append(listing.others, relative)
		}
		return nil
	})
	if err != nil {
		return directoryListing{}, fmt.Errorf("scan folder: %w", err)
	}
	slices.Sort(listing.markdown)
	slices.Sort(listing.others)
	return listing, nil
}
