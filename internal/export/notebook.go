package export

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"logbook/internal/platform"
)

// looseNotesFolder is the folder name used when the loose notes are exported.
const looseNotesFolder = "Loose notes"

// NotebookExport says where a notebook was exported and how many notes.
type NotebookExport struct {
	Folder string `json:"folder"`
	Notes  int    `json:"notes"`
}

// ExportNotebook copies the notes of a notebook into a new folder inside
// destDir, keeping the notebook's sections as subfolders. notebook is the
// folder name, empty for the loose notes. It always writes into a new
// folder ("Biology 2" when "Biology" exists), so nothing is overwritten.
func (s *Service) ExportNotebook(notebook string, noteIDs []int64, destDir string) (NotebookExport, error) {
	if strings.ContainsAny(notebook, `/\`) || strings.HasPrefix(notebook, ".") {
		return NotebookExport{}, fmt.Errorf("export notebook: invalid notebook name")
	}
	safeDest, err := validateExportPath(destDir)
	if err != nil {
		return NotebookExport{}, fmt.Errorf("export notebook: %w", err)
	}
	if info, err := os.Stat(safeDest); err != nil || !info.IsDir() {
		return NotebookExport{}, fmt.Errorf("export notebook: the destination is not a folder")
	}

	files := make(map[string]string, len(noteIDs))
	for _, noteID := range noteIDs {
		note, err := s.notes.Get(noteID)
		if err != nil {
			return NotebookExport{}, err
		}
		relative, err := pathInsideNotebook(notebook, note.SourcePath)
		if err != nil {
			return NotebookExport{}, fmt.Errorf("export notebook: note %d: %w", noteID, err)
		}
		files[freeKey(files, relative)] = note.BodyMarkdown
	}

	folderName := notebook
	if folderName == "" {
		folderName = looseNotesFolder
	}
	root, err := newExportFolder(safeDest, folderName)
	if err != nil {
		return NotebookExport{}, err
	}
	for relative, body := range files {
		if err := platform.AtomicCreate(filepath.Join(root, relative), []byte(body), 0o600); err != nil {
			return NotebookExport{}, fmt.Errorf("export notebook: %w", err)
		}
	}
	if err := s.recordExport("notebook", filepath.Base(root)); err != nil {
		return NotebookExport{}, err
	}
	return NotebookExport{Folder: root, Notes: len(files)}, nil
}

// pathInsideNotebook returns a note's path below its notebook folder, and
// refuses a note that is not in that notebook or whose path could leave it.
func pathInsideNotebook(notebook string, sourcePath string) (string, error) {
	parts := strings.Split(strings.ReplaceAll(sourcePath, `\`, "/"), "/")
	for _, part := range parts {
		if part == "" || part == "." || part == ".." {
			return "", fmt.Errorf("unsafe note path")
		}
	}
	if notebook == "" {
		// A loose note is exported by its file name alone.
		return parts[len(parts)-1], nil
	}
	if len(parts) < 2 || parts[0] != notebook {
		return "", fmt.Errorf("the note is not in notebook %q", notebook)
	}
	return filepath.Join(parts[1:]...), nil
}

func newExportFolder(destDir string, name string) (string, error) {
	candidate := filepath.Join(destDir, name)
	for n := 2; n < 10000; n++ {
		err := os.Mkdir(candidate, 0o700)
		if err == nil {
			return candidate, nil
		}
		if !os.IsExist(err) {
			return "", fmt.Errorf("export notebook: create folder: %w", err)
		}
		candidate = filepath.Join(destDir, fmt.Sprintf("%s %d", name, n))
	}
	return "", fmt.Errorf("export notebook: no free folder name for %q", name)
}

// freeKey keeps two notes with the same file name from landing on one file.
func freeKey(files map[string]string, relative string) string {
	ext := filepath.Ext(relative)
	candidate := relative
	for n := 2; ; n++ {
		if _, taken := files[candidate]; !taken {
			return candidate
		}
		candidate = fmt.Sprintf("%s %d%s", strings.TrimSuffix(relative, ext), n, ext)
	}
}
