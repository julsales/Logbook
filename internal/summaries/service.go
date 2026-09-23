package summaries

import (
	"context"
	"fmt"
	"log/slog"

	"logbook/internal/ai"
	"logbook/internal/notes"
	"logbook/internal/workspace"
)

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

	cached, found, err := newRepository(current.DB()).get(noteID)
	if err != nil {
		return Summary{}, err
	}
	if !found {
		return Summary{NoteID: noteID}, nil
	}

	cached.Stale = cached.SourceHash != "" && cached.SourceHash != note.ContentHash
	return cached, nil
}

func (s *Service) Generate(ctx context.Context, noteID int64, modelID string) (Summary, error) {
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

	current, err := s.currentWorkspace()
	if err != nil {
		return Summary{}, err
	}

	summary, err := newRepository(current.DB()).upsert(noteID, markdown, note.ContentHash)
	if err != nil {
		return Summary{}, err
	}

	if s.logger != nil {
		s.logger.Info("summary generation finished", "model", modelID, "note_id", noteID)
	}

	return summary, nil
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

	summary, err := newRepository(current.DB()).updateMarkdown(noteID, markdown)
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
