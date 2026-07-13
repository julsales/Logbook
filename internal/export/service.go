package export

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"time"

	"logbook/internal/notes"
	"logbook/internal/platform"
	"logbook/internal/workspace"
)

type notesProvider interface {
	Get(id int64) (notes.Note, error)
}

type workspaceProvider interface {
	Current() (*workspace.Workspace, error)
}

type Service struct {
	notes      notesProvider
	workspaces workspaceProvider
}

func NewService(notes notesProvider, workspaces workspaceProvider) *Service {
	return &Service{notes: notes, workspaces: workspaces}
}

type NoteForExport struct {
	Title        string `json:"title"`
	BodyMarkdown string `json:"bodyMarkdown"`
	Source       string `json:"source"`
}

func validateExportPath(destPath string) (string, error) {
	abs, err := filepath.Abs(destPath)
	if err != nil {
		return "", fmt.Errorf("resolve export path: %w", err)
	}
	parent := filepath.Dir(abs)
	resolvedParent, err := filepath.EvalSymlinks(parent)
	if err == nil {
		abs = filepath.Join(resolvedParent, filepath.Base(abs))
	} else if !os.IsNotExist(err) {
		return "", fmt.Errorf("resolve export parent path: %w", err)
	}
	return abs, nil
}

func (s *Service) ExportMarkdown(noteID int64, destPath string) error {
	note, err := s.notes.Get(noteID)
	if err != nil {
		return err
	}
	safePath, err := validateExportPath(destPath)
	if err != nil {
		return fmt.Errorf("export markdown: %w", err)
	}
	if err := platform.AtomicReplace(safePath, []byte(note.BodyMarkdown), 0o600); err != nil {
		return fmt.Errorf("export markdown: %w", err)
	}
	return s.recordExport("markdown", safePath)
}

func (s *Service) ExportTxt(noteID int64, destPath string) error {
	note, err := s.notes.Get(noteID)
	if err != nil {
		return err
	}
	safePath, err := validateExportPath(destPath)
	if err != nil {
		return fmt.Errorf("export txt: %w", err)
	}
	if err := platform.AtomicReplace(safePath, []byte(note.BodyMarkdown), 0o600); err != nil {
		return fmt.Errorf("export txt: %w", err)
	}
	return s.recordExport("txt", safePath)
}

func (s *Service) ExportJSON(noteID int64, destPath string) error {
	note, err := s.notes.Get(noteID)
	if err != nil {
		return err
	}
	payload := NoteForExport{
		Title:        note.Title,
		BodyMarkdown: note.BodyMarkdown,
		Source:       note.Source,
	}
	raw, err := json.MarshalIndent(payload, "", "  ")
	if err != nil {
		return fmt.Errorf("marshal note for export: %w", err)
	}
	safePath, err := validateExportPath(destPath)
	if err != nil {
		return fmt.Errorf("export json: %w", err)
	}
	if err := platform.AtomicReplace(safePath, raw, 0o600); err != nil {
		return fmt.Errorf("export json: %w", err)
	}
	return s.recordExport("json", safePath)
}

func (s *Service) ExportAnkiTSV(noteID int64, destPath string) error {
	note, err := s.notes.Get(noteID)
	if err != nil {
		return err
	}
	cards := deriveAnkiCards(note.BodyMarkdown)
	var lines []string
	lines = append(lines, "Front\tBack")
	lines = append(lines, cards...)
	content := strings.Join(lines, "\n") + "\n"
	safePath, err := validateExportPath(destPath)
	if err != nil {
		return fmt.Errorf("export anki tsv: %w", err)
	}
	if err := platform.AtomicReplace(safePath, []byte(content), 0o600); err != nil {
		return fmt.Errorf("export anki tsv: %w", err)
	}
	return s.recordExport("anki", safePath)
}

func (s *Service) recordExport(kind string, destPath string) error {
	current, err := s.workspaces.Current()
	if err != nil {
		return fmt.Errorf("record export: %w", err)
	}
	now := time.Now().UTC().Format(time.RFC3339Nano)
	if _, err := current.DB().Exec(`INSERT INTO exports (kind, destination_path, created_at) VALUES (?, ?, ?)`, kind, destPath, now); err != nil {
		return fmt.Errorf("record export: %w", err)
	}
	return nil
}

func deriveAnkiCards(body string) []string {
	lines := strings.Split(body, "\n")
	var cards []string
	for _, line := range lines {
		line = strings.TrimSpace(line)
		if line == "" {
			continue
		}
		card := fmt.Sprintf("%s\t%s", line, "")
		cards = append(cards, card)
	}
	return cards
}