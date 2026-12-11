package summaries

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"strings"

	"logbook/internal/ai"
	"logbook/internal/notes"
	"logbook/internal/workspace"
)

// ErrEmptySummary rejects saving a summary with no text.
var ErrEmptySummary = errors.New("the summary is empty")

type workspaceProvider interface {
	Current() (*workspace.Workspace, error)
}

// summaryInstructions is the trusted task sent ahead of the untrusted note
// body. Without it the model only sees the delimited document and has no task.
const summaryInstructions = "Summarize the document below as concise Markdown for a student's study notes. Cover the key ideas, definitions, and facts worth reviewing. Use only the document; do not invent details."

type Service struct {
	workspaces workspaceProvider
	notes      *notes.Service
	completer  Completer
	logger     *slog.Logger
}

func NewService(workspaces workspaceProvider, noteService *notes.Service, completer Completer, logger *slog.Logger) *Service {
	return &Service{
		workspaces: workspaces,
		notes:      noteService,
		completer:  completer,
		logger:     logger,
	}
}

func (s *Service) Get(noteID int64) (Summary, error) {
	note, err := s.notes.Get(noteID)
	if err != nil {
		return Summary{}, err
	}

	current, err := s.currentWorkspace()
	if err != nil {
		return Summary{}, err
	}

	cached, found, err := newRepository(current.DB()).getLatest(noteID)
	if err != nil {
		return Summary{}, err
	}
	if !found {
		return Summary{NoteID: noteID}, nil
	}

	cached.Stale = cached.SourceHash != "" && cached.SourceHash != note.ContentHash
	return cached, nil
}

// List returns every saved summary of the note, newest first.
func (s *Service) List(noteID int64) ([]Summary, error) {
	note, err := s.notes.Get(noteID)
	if err != nil {
		return nil, err
	}

	current, err := s.currentWorkspace()
	if err != nil {
		return nil, err
	}

	list, err := newRepository(current.DB()).list(noteID)
	if err != nil {
		return nil, err
	}
	for i := range list {
		list[i].Stale = list[i].SourceHash != "" && list[i].SourceHash != note.ContentHash
	}
	return list, nil
}

// Generate writes a summary of the note and saves it.
func (s *Service) Generate(ctx context.Context, noteID int64, modelID string) (Summary, error) {
	draft, err := s.Draft(ctx, noteID, modelID)
	if err != nil {
		return Summary{}, err
	}

	current, err := s.currentWorkspace()
	if err != nil {
		return Summary{}, err
	}
	return newRepository(current.DB()).insert(noteID, ScopeNote, draft.Markdown, draft.SourceHash)
}

// Draft writes a summary of the note and returns it without saving it: the
// saved summary changes only when the person saves the draft.
func (s *Service) Draft(ctx context.Context, noteID int64, modelID string) (Summary, error) {
	if err := ai.ValidateModelID(modelID); err != nil {
		if s.logger != nil {
			s.logger.Warn("summary generation rejected", "reason", "unknown model")
		}
		return Summary{}, err
	}

	note, err := s.notes.Get(noteID)
	if err != nil {
		return Summary{}, err
	}

	if s.logger != nil {
		s.logger.Info("summary generation started", "model", modelID, "note_id", noteID)
	}

	markdown, err := s.completer.Complete(ctx, modelID, summaryInstructions, note.BodyMarkdown)
	if err != nil {
		if s.logger != nil {
			// Completer errors may contain the untrusted note, prompt, or response.
			s.logger.Error("summary generation failed", "model", modelID, "note_id", noteID)
		}
		return Summary{}, fmt.Errorf("generate summary: %w", err)
	}

	if s.logger != nil {
		s.logger.Info("summary generation finished", "model", modelID, "note_id", noteID)
	}

	return Summary{NoteID: noteID, Markdown: markdown, SourceHash: note.ContentHash}, nil
}

// Save stores markdown as a saved whole-note summary without overwriting
// earlier summaries. sourceHash is the note content the summary was written
// from; empty means the note as it is now.
func (s *Service) Save(noteID int64, markdown, sourceHash string) (Summary, error) {
	return s.saveWithScope(noteID, ScopeNote, markdown, sourceHash)
}

// SaveSelection stores markdown as a saved selection summary of noteID.
func (s *Service) SaveSelection(noteID int64, markdown string) (Summary, error) {
	return s.saveWithScope(noteID, ScopeSelection, markdown, "")
}

func (s *Service) saveWithScope(noteID int64, scope, markdown, sourceHash string) (Summary, error) {
	if strings.TrimSpace(markdown) == "" {
		return Summary{}, ErrEmptySummary
	}

	note, err := s.notes.Get(noteID)
	if err != nil {
		return Summary{}, err
	}
	if sourceHash == "" {
		sourceHash = note.ContentHash
	}

	current, err := s.currentWorkspace()
	if err != nil {
		return Summary{}, err
	}

	summary, err := newRepository(current.DB()).insert(noteID, scope, markdown, sourceHash)
	if err != nil {
		return Summary{}, err
	}
	summary.Stale = summary.SourceHash != note.ContentHash
	return summary, nil
}

// Delete removes every saved summary of noteID. A note without one is not an error.
func (s *Service) Delete(noteID int64) error {
	current, err := s.currentWorkspace()
	if err != nil {
		return err
	}
	return newRepository(current.DB()).deleteAll(noteID)
}

// DeleteByID removes one saved summary by id. A missing id is not an error.
func (s *Service) DeleteByID(summaryID int64) error {
	current, err := s.currentWorkspace()
	if err != nil {
		return err
	}
	return newRepository(current.DB()).deleteByID(summaryID)
}

func (s *Service) Update(noteID int64, markdown string) (Summary, error) {
	note, err := s.notes.Get(noteID)
	if err != nil {
		return Summary{}, err
	}

	current, err := s.currentWorkspace()
	if err != nil {
		return Summary{}, err
	}

	repo := newRepository(current.DB())
	latest, found, err := repo.getLatest(noteID)
	if err != nil {
		return Summary{}, err
	}
	if !found {
		return Summary{}, fmt.Errorf("note summary not found")
	}

	summary, err := repo.updateByID(latest.ID, markdown)
	if err != nil {
		return Summary{}, err
	}

	summary.Stale = summary.SourceHash != "" && summary.SourceHash != note.ContentHash
	return summary, nil
}

// UpdateByID updates the markdown of one saved summary.
func (s *Service) UpdateByID(summaryID int64, markdown string) (Summary, error) {
	if strings.TrimSpace(markdown) == "" {
		return Summary{}, ErrEmptySummary
	}

	current, err := s.currentWorkspace()
	if err != nil {
		return Summary{}, err
	}

	summary, err := newRepository(current.DB()).updateByID(summaryID, markdown)
	if err != nil {
		return Summary{}, err
	}

	note, err := s.notes.Get(summary.NoteID)
	if err != nil {
		return Summary{}, err
	}
	summary.Stale = summary.SourceHash != "" && summary.SourceHash != note.ContentHash
	return summary, nil
}

func (s *Service) currentWorkspace() (*workspace.Workspace, error) {
	current, err := s.workspaces.Current()
	if err != nil {
		return nil, err
	}
	if current == nil {
		return nil, fmt.Errorf("workspace not open")
	}
	return current, nil
}
