package export

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"time"

	"logbook/internal/flashcards"
	"logbook/internal/notes"
	"logbook/internal/platform"
	"logbook/internal/workspace"
)

type notesProvider interface {
	Get(id int64) (notes.Note, error)
}

type flashcardsProvider interface {
	ListByNote(noteID int64) ([]flashcards.Flashcard, error)
}

type workspaceProvider interface {
	Current() (*workspace.Workspace, error)
}

type NoteForExport struct {
	Title        string `json:"title"`
	BodyMarkdown string `json:"bodyMarkdown"`
	Source       string `json:"source"`
}

type Service struct {
	notes      notesProvider
	flashcards flashcardsProvider
	workspaces workspaceProvider
}

func NewService(notes notesProvider, workspaces workspaceProvider, flashcards flashcardsProvider) *Service {
	return &Service{notes: notes, flashcards: flashcards, workspaces: workspaces}
}

func validateExportPath(destPath string) (string, error) {
	if destPath == "" {
		return "", fmt.Errorf("export destination path is empty")
	}

	parts := strings.Split(filepath.ToSlash(destPath), "/")
	for _, part := range parts {
		if part == ".." {
			return "", fmt.Errorf("export destination path contains traversal components")
		}
	}

	clean := filepath.Clean(destPath)
	abs, err := filepath.Abs(clean)
	if err != nil {
		return "", fmt.Errorf("resolve export destination: %w", err)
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
	return s.recordExport("markdown", filepath.Base(safePath))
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
	if err := platform.AtomicReplace(safePath, []byte(markdownToPlainText(note.BodyMarkdown)), 0o600); err != nil {
		return fmt.Errorf("export txt: %w", err)
	}
	return s.recordExport("txt", filepath.Base(safePath))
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
	return s.recordExport("json", filepath.Base(safePath))
}

func (s *Service) ExportAnkiTSV(noteID int64, destPath string) error {
	note, err := s.notes.Get(noteID)
	if err != nil {
		return err
	}

	var content string
	if s.flashcards != nil {
		cards, listErr := s.flashcards.ListByNote(noteID)
		if listErr != nil {
			return listErr
		}
		exportCards := make([]ankiCard, 0, len(cards))
		for _, card := range cards {
			exportCards = append(exportCards, ankiCard{Front: card.Front, Back: card.Back})
		}
		content = ankiTSVFromCards(exportCards, note.Title, note.BodyMarkdown)
	} else {
		content = ankiTSV(note.Title, note.BodyMarkdown)
	}
	safePath, err := validateExportPath(destPath)
	if err != nil {
		return fmt.Errorf("export anki tsv: %w", err)
	}
	if err := platform.AtomicReplace(safePath, []byte(content), 0o600); err != nil {
		return fmt.Errorf("export anki tsv: %w", err)
	}
	return s.recordExport("anki-tsv", filepath.Base(safePath))
}

func (s *Service) recordExport(kind string, destPath string) error {
	current, err := s.workspaces.Current()
	if err != nil {
		return err
	}
	now := time.Now().UTC().Format(time.RFC3339Nano)
	if _, err := current.DB().Exec(
		`INSERT INTO exports (kind, destination_path, created_at) VALUES (?, ?, ?)`,
		kind,
		destPath,
		now,
	); err != nil {
		return fmt.Errorf("export completed with bookkeeping warning: %w", err)
	}
	return nil
}
