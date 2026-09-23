package studyactions

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"log/slog"
	"strings"

	"logbook/internal/ai"
	"logbook/internal/notes"
	"logbook/internal/workspace"
)

var (
	ErrEmptySelection = errors.New("empty selection")
	ErrNotFound       = errors.New("study artifact not found")
)

// Trusted task instructions sent ahead of the untrusted document text. Without
// them the model only sees the delimited document and has no task.
const (
	selectionSummaryInstructions = "Summarize the selected text below as concise Markdown for a student. Use only the selection."
	selectionExplainInstructions = "Explain the selected text below in clear, simple language for a student. Prefer plain prose and short examples grounded in the text."
	flashcardDraftInstructions   = "Create study flashcards from the document below. Write each card as a line starting with `Q:` followed by a line starting with `A:`. Output only the cards."
)

type workspaceProvider interface {
	Current() (*workspace.Workspace, error)
}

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

func (s *Service) SummarizeSelection(ctx context.Context, noteID int64, modelID, selection string) (Artifact, error) {
	return s.runSelectionAction(ctx, noteID, modelID, selection, KindSelectionSummary, "selection summary")
}

func (s *Service) ExplainSelection(ctx context.Context, noteID int64, modelID, selection string) (Artifact, error) {
	return s.runSelectionAction(ctx, noteID, modelID, selection, KindExplain, "selection explain")
}

func (s *Service) DraftFlashcards(ctx context.Context, noteID int64, modelID, selectionOrBody string) (Artifact, error) {
	if err := ai.ValidateModelID(modelID); err != nil {
		if s.logger != nil {
			s.logger.Warn("flashcard draft rejected", "reason", "unknown model")
		}
		return Artifact{}, err
	}

	document := strings.TrimSpace(selectionOrBody)
	if document == "" {
		return Artifact{}, ErrEmptySelection
	}

	current, err := s.currentWorkspace()
	if err != nil {
		return Artifact{}, err
	}

	note, err := s.notes.Get(noteID)
	if err != nil {
		return Artifact{}, err
	}

	if s.logger != nil {
		s.logger.Info("flashcard draft started", "model", modelID, "note_id", noteID)
	}

	markdown, err := s.completer.Complete(ctx, modelID, flashcardDraftInstructions, document)
	if err != nil {
		if s.logger != nil {
			// Completer errors may contain the untrusted note, prompt, or response.
			s.logger.Error("flashcard draft failed", "model", modelID, "note_id", noteID)
		}
		return Artifact{}, fmt.Errorf("draft flashcards: %w", err)
	}

	artifact, err := newRepository(current.DB()).insert(noteID, KindFlashcardDraft, markdown, note.ContentHash)
	if err != nil {
		return Artifact{}, err
	}

	if s.logger != nil {
		s.logger.Info("flashcard draft finished", "model", modelID, "note_id", noteID)
	}

	return artifact, nil
}

func (s *Service) runSelectionAction(ctx context.Context, noteID int64, modelID, selection, kind, action string) (Artifact, error) {
	if err := ai.ValidateModelID(modelID); err != nil {
		if s.logger != nil {
			s.logger.Warn(action+" rejected", "reason", "unknown model")
		}
		return Artifact{}, err
	}

	trimmed := strings.TrimSpace(selection)
	if trimmed == "" {
		return Artifact{}, ErrEmptySelection
	}

	current, err := s.currentWorkspace()
	if err != nil {
		return Artifact{}, err
	}

	note, err := s.notes.Get(noteID)
	if err != nil {
		return Artifact{}, err
	}

	if s.logger != nil {
		s.logger.Info(action+" started", "model", modelID, "note_id", noteID)
	}

	instructions := selectionSummaryInstructions
	if kind == KindExplain {
		instructions = selectionExplainInstructions
	}

	markdown, err := s.completer.Complete(ctx, modelID, instructions, trimmed)
	if err != nil {
		if s.logger != nil {
			// Completer errors may contain the untrusted selection, prompt, or response.
			s.logger.Error(action+" failed", "model", modelID, "note_id", noteID)
		}
		return Artifact{}, fmt.Errorf("%s: %w", action, err)
	}

	artifact, err := newRepository(current.DB()).insert(noteID, kind, markdown, note.ContentHash)
	if err != nil {
		return Artifact{}, err
	}

	if s.logger != nil {
		s.logger.Info(action+" finished", "model", modelID, "note_id", noteID)
	}

	return artifact, nil
}

func (s *Service) Get(id int64) (Artifact, error) {
	current, err := s.currentWorkspace()
	if err != nil {
		return Artifact{}, err
	}
	return s.GetOn(current.DB(), id)
}

// GetOn loads an artifact from the provided workspace database.
func (s *Service) GetOn(db *sql.DB, id int64) (Artifact, error) {
	if db == nil {
		return Artifact{}, fmt.Errorf("workspace not open")
	}
	return newRepository(db).get(id)
}

// DeleteInTx removes an artifact inside an existing transaction.
// Returns ErrNotFound when the row is already gone or does not match.
func (s *Service) DeleteInTx(tx *sql.Tx, id, noteID int64, kind string) error {
	if tx == nil {
		return fmt.Errorf("study artifact delete: nil transaction")
	}
	return newRepository(tx).delete(id, noteID, kind)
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
