package notebooks

import (
	"errors"
	"fmt"
	"os"
	"path"
	"path/filepath"
	"slices"
	"strings"

	"logbook/internal/notes"
	"logbook/internal/workspace"
)

type workspaceProvider interface {
	Current() (*workspace.Workspace, error)
}

// noteStore is the part of the notes service that owns note files and paths.
type noteStore interface {
	CreateIn(title string, body string, folder string) (notes.Note, error)
	MoveToFolder(id int64, folder string) (notes.Note, error)
	Paths() ([]notes.NotePath, error)
	RenameFolder(oldFolder string, newFolder string) error
}

type Service struct {
	workspaces workspaceProvider
	notes      noteStore
}

func NewService(workspaces workspaceProvider, noteStore noteStore) *Service {
	return &Service{workspaces: workspaces, notes: noteStore}
}

type shelfSource struct {
	repo     repository
	filesDir string
}

func (s *Service) source() (shelfSource, error) {
	current, err := s.workspaces.Current()
	if err != nil {
		return shelfSource{}, err
	}
	workspaceMetadata, err := current.Metadata()
	if err != nil {
		return shelfSource{}, fmt.Errorf("workspace metadata: %w", err)
	}
	return shelfSource{repo: repository{db: current.DB()}, filesDir: workspaceMetadata.FilesPath}, nil
}

// List returns the shelf: favourites first, then the other notebooks by name,
// then Loose notes. Loose notes is always present.
func (s *Service) List() ([]Notebook, error) {
	source, err := s.source()
	if err != nil {
		return nil, err
	}
	folders, err := notebookFolders(source.filesDir)
	if err != nil {
		return nil, err
	}
	stored, err := source.repo.all()
	if err != nil {
		return nil, err
	}
	paths, err := s.notes.Paths()
	if err != nil {
		return nil, err
	}

	byName := map[string]*Notebook{}
	shelf := make([]*Notebook, 0, len(folders)+1)
	for _, folder := range folders {
		notebook := &Notebook{Name: folder.name, Color: defaultColor(folder.name), NoteIDs: []int64{}, Sections: []Section{}}
		for _, section := range folder.sections {
			notebook.Sections = append(notebook.Sections, Section{Name: section, NoteIDs: []int64{}})
		}
		byName[folder.name] = notebook
		shelf = append(shelf, notebook)
	}
	loose := &Notebook{Loose: true, Color: ColorNeutral, NoteIDs: []int64{}, Sections: []Section{}}
	shelf = append(shelf, loose)
	byName[""] = loose

	for _, notePath := range paths {
		name, section := Placement(notePath.SourcePath)
		notebook, ok := byName[name]
		if !ok {
			// The folder is gone from disk; reconciliation reports the missing
			// file, and the note stays reachable as a loose note.
			notebook, section = loose, ""
		}
		notebook.add(notePath.ID, section)
	}
	for name, entry := range stored {
		notebook, ok := byName[name]
		if !ok {
			continue
		}
		if !notebook.Loose && validColor(entry.color) {
			notebook.Color = entry.color
		}
		notebook.Favorite = entry.favorite
		notebook.FavoritedAt = entry.favoritedAt
		notebook.OutOfReview = entry.outOfReview
	}

	slices.SortStableFunc(shelf, compareShelf)
	result := make([]Notebook, 0, len(shelf))
	for _, notebook := range shelf {
		result = append(result, *notebook)
	}
	return result, nil
}

func (n *Notebook) add(noteID int64, section string) {
	n.NoteCount++
	if section == "" {
		n.NoteIDs = append(n.NoteIDs, noteID)
		return
	}
	for index := range n.Sections {
		if n.Sections[index].Name == section {
			n.Sections[index].NoteIDs = append(n.Sections[index].NoteIDs, noteID)
			return
		}
	}
	n.Sections = append(n.Sections, Section{Name: section, NoteIDs: []int64{noteID}})
	slices.SortFunc(n.Sections, func(a, b Section) int { return compareNames(a.Name, b.Name) })
}

func compareShelf(a, b *Notebook) int {
	if a.Favorite != b.Favorite {
		if a.Favorite {
			return -1
		}
		return 1
	}
	if a.Loose != b.Loose {
		if a.Loose {
			return 1
		}
		return -1
	}
	return compareNames(a.Name, b.Name)
}

func compareNames(a, b string) int {
	if byFold := strings.Compare(strings.ToLower(a), strings.ToLower(b)); byFold != 0 {
		return byFold
	}
	return strings.Compare(a, b)
}

type folderEntry struct {
	name     string
	sections []string
}

// notebookFolders reads the real folders of the files folder. Symlinks are
// not followed, so a link cannot bring an outside folder onto the shelf.
func notebookFolders(filesDir string) ([]folderEntry, error) {
	names, err := plainFolders(filesDir)
	if err != nil {
		return nil, fmt.Errorf("read notebooks: %w", err)
	}
	folders := make([]folderEntry, 0, len(names))
	for _, name := range names {
		if !isNotebookFolder(name) {
			continue
		}
		sections, err := plainFolders(filepath.Join(filesDir, name))
		if err != nil {
			return nil, fmt.Errorf("read sections of %s: %w", name, err)
		}
		folders = append(folders, folderEntry{name: name, sections: sections})
	}
	return folders, nil
}

func plainFolders(dir string) ([]string, error) {
	entries, err := os.ReadDir(dir)
	if err != nil {
		return nil, err
	}
	var names []string
	for _, entry := range entries {
		if entry.Type()&os.ModeSymlink != 0 || !entry.IsDir() || strings.HasPrefix(entry.Name(), ".") {
			continue
		}
		names = append(names, entry.Name())
	}
	slices.SortFunc(names, compareNames)
	return names, nil
}

// AvailableName returns name, or name with a number after it when a notebook
// (or any other entry of the files folder) already uses it. Names are
// compared without letter case, so the result is safe on every filesystem.
func (s *Service) AvailableName(name string) (string, error) {
	clean, err := cleanName(name)
	if err != nil {
		return "", err
	}
	source, err := s.source()
	if err != nil {
		return "", err
	}
	return availableName(source.filesDir, clean)
}

func availableName(filesDir string, name string) (string, error) {
	entries, err := os.ReadDir(filesDir)
	if err != nil {
		return "", fmt.Errorf("read notebooks: %w", err)
	}
	taken := map[string]bool{}
	for _, entry := range entries {
		taken[strings.ToLower(entry.Name())] = true
	}
	candidate := name
	for n := 2; taken[strings.ToLower(candidate)]; n++ {
		candidate = fmt.Sprintf("%s %d", name, n)
	}
	return cleanName(candidate)
}

// Create makes an empty folder for a new notebook. A repeated name gets a
// number ("Biology 2"). An empty colour picks one from the name.
func (s *Service) Create(name string, color string) (Notebook, error) {
	clean, err := cleanName(name)
	if err != nil {
		return Notebook{}, err
	}
	if color != "" && !validColor(color) {
		return Notebook{}, fmt.Errorf("%w: %q", ErrInvalidColor, color)
	}
	source, err := s.source()
	if err != nil {
		return Notebook{}, err
	}
	final, err := availableName(source.filesDir, clean)
	if err != nil {
		return Notebook{}, err
	}
	if color == "" {
		color = defaultColor(final)
	}
	full, err := notes.ResolveFolder(source.filesDir, final)
	if err != nil {
		return Notebook{}, fmt.Errorf("%w: %v", ErrInvalidName, err)
	}
	if err := os.Mkdir(full, 0o700); err != nil {
		return Notebook{}, fmt.Errorf("create notebook folder: %w", err)
	}
	if err := source.repo.setColor(final, color); err != nil {
		return Notebook{}, err
	}
	// A folder removed outside the app leaves its row behind: a new notebook
	// of that name must not inherit being out of review.
	if err := source.repo.setOutOfReview(final, color, false); err != nil {
		return Notebook{}, err
	}
	return Notebook{Name: final, Color: color, NoteIDs: []int64{}, Sections: []Section{}}, nil
}

// existing returns the notebook called name, which must be a real notebook
// (not Loose notes).
func (s *Service) existing(name string) (Notebook, error) {
	if name == "" {
		return Notebook{}, fmt.Errorf("%w: Loose notes is not a folder", ErrInvalidName)
	}
	return s.find(name)
}

func (s *Service) find(name string) (Notebook, error) {
	shelf, err := s.List()
	if err != nil {
		return Notebook{}, err
	}
	for _, notebook := range shelf {
		if notebook.Name == name {
			return notebook, nil
		}
	}
	return Notebook{}, fmt.Errorf("%w: %q", ErrNotFound, name)
}

func (s *Service) Rename(name string, newName string) (Notebook, error) {
	notebook, err := s.existing(name)
	if err != nil {
		return Notebook{}, err
	}
	clean, err := cleanName(newName)
	if err != nil {
		return Notebook{}, err
	}
	if clean == name {
		return notebook, nil
	}
	source, err := s.source()
	if err != nil {
		return Notebook{}, err
	}
	if !strings.EqualFold(clean, name) {
		free, err := availableName(source.filesDir, clean)
		if err != nil {
			return Notebook{}, err
		}
		if free != clean {
			return Notebook{}, ErrNameTaken
		}
	}
	if err := s.notes.RenameFolder(name, clean); err != nil {
		if errors.Is(err, notes.ErrFolderExists) {
			return Notebook{}, ErrNameTaken
		}
		return Notebook{}, err
	}
	if err := source.repo.rename(name, clean, notebook.Color); err != nil {
		return Notebook{}, err
	}
	return s.find(clean)
}

func (s *Service) SetColor(name string, color string) error {
	if !validColor(color) {
		return fmt.Errorf("%w: %q", ErrInvalidColor, color)
	}
	if _, err := s.existing(name); err != nil {
		return err
	}
	source, err := s.source()
	if err != nil {
		return err
	}
	return source.repo.setColor(name, color)
}

// SetFavorite marks a notebook, or Loose notes (the empty name), as favourite.
func (s *Service) SetFavorite(name string, favorite bool) error {
	notebook, err := s.find(name)
	if err != nil {
		return err
	}
	source, err := s.source()
	if err != nil {
		return err
	}
	return source.repo.setFavorite(name, notebook.Color, favorite)
}

// Metadata returns what SQLite keeps about a notebook: its colour, whether it
// is a favourite and whether the review leaves it out. The trash stores it so a
// restore brings it back.
func (s *Service) Metadata(name string) (Metadata, error) {
	notebook, err := s.existing(name)
	if err != nil {
		return Metadata{}, err
	}
	return Metadata{
		Color:       notebook.Color,
		Favorite:    notebook.Favorite,
		FavoritedAt: notebook.FavoritedAt,
		OutOfReview: notebook.OutOfReview,
	}, nil
}

// RestoreMetadata gives a notebook back the metadata it had before it was
// deleted. An unknown colour falls back to the folder's default.
func (s *Service) RestoreMetadata(name string, saved Metadata) error {
	if _, err := s.existing(name); err != nil {
		return err
	}
	source, err := s.source()
	if err != nil {
		return err
	}
	if !validColor(saved.Color) {
		saved.Color = defaultColor(name)
	}
	return source.repo.restore(name, saved)
}

// Forget drops the metadata of a notebook whose folder left the shelf.
func (s *Service) Forget(name string) error {
	if name == "" {
		return fmt.Errorf("%w: Loose notes is not a folder", ErrInvalidName)
	}
	source, err := s.source()
	if err != nil {
		return err
	}
	return source.repo.remove(name)
}

// CreateSection makes an empty folder inside a notebook.
func (s *Service) CreateSection(notebook string, section string) error {
	folder, err := s.Folder(notebook, section)
	if err != nil {
		return err
	}
	if section == "" || notebook == "" {
		return fmt.Errorf("%w: a section needs a notebook and a name", ErrInvalidName)
	}
	source, err := s.source()
	if err != nil {
		return err
	}
	full, err := notes.ResolveFolder(source.filesDir, folder)
	if err != nil {
		return fmt.Errorf("%w: %v", ErrInvalidName, err)
	}
	if err := os.Mkdir(full, 0o700); err != nil {
		if os.IsExist(err) {
			return ErrNameTaken
		}
		return fmt.Errorf("create section folder: %w", err)
	}
	return nil
}

// MoveNote moves a note into a notebook, or into one of its sections. Empty
// names move it to Loose notes.
func (s *Service) MoveNote(noteID int64, notebook string, section string) (notes.Note, error) {
	folder, err := s.Folder(notebook, section)
	if err != nil {
		return notes.Note{}, err
	}
	return s.notes.MoveToFolder(noteID, folder)
}

// CreateNote creates a manual note inside a notebook or one of its sections.
func (s *Service) CreateNote(notebook string, section string, title string, body string) (notes.Note, error) {
	folder, err := s.Folder(notebook, section)
	if err != nil {
		return notes.Note{}, err
	}
	return s.notes.CreateIn(title, body, folder)
}

// Folder validates a notebook and optional section and returns their folder,
// relative to the files folder. The notebook must exist; empty names are the
// root, where loose notes live.
func (s *Service) Folder(notebook string, section string) (string, error) {
	if notebook == "" {
		if section != "" {
			return "", fmt.Errorf("%w: Loose notes has no sections", ErrInvalidName)
		}
		return "", nil
	}
	// The names are compared with the folders on disk, so a notebook or
	// section that exists is accepted as it is; only a new name is checked.
	found, err := s.find(notebook)
	if err != nil {
		return "", err
	}
	if section == "" {
		return notebook, nil
	}
	for _, existing := range found.Sections {
		if existing.Name == section {
			return path.Join(notebook, section), nil
		}
	}
	cleanSection, err := cleanName(section)
	if err != nil {
		return "", err
	}
	return path.Join(notebook, cleanSection), nil
}
