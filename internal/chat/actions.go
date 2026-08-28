package chat

import (
	"context"
	"fmt"
	"strings"

	"logbook/internal/ai"
	"logbook/internal/flashcards"
	"logbook/internal/quizzes"
	"logbook/internal/studyactions"
)

const (
	ActionSummarizeSelection = "summarize_selection"
	ActionExplainSelection   = "explain_selection"
	ActionDraftFlashcards    = "draft_flashcards"
	ActionStartQuiz          = "start_quiz"
)

// Proposal is a typed chat action result awaiting user confirmation or UI handoff.
type Proposal struct {
	ID       int64                `json:"id"`
	NoteID   int64                `json:"noteId"`
	Kind     string               `json:"kind"`
	Markdown string               `json:"markdown"`
	Quiz     *quizzes.StartResult `json:"quiz,omitempty"`
}

func (s *Service) SetStudyTools(actions *studyactions.Service, cards *flashcards.Service, quizSvc *quizzes.Service) {
	s.studyactions = actions
	s.flashcards = cards
	s.quizzes = quizSvc
}

func (s *Service) ProposeAction(ctx context.Context, noteID int64, kind, selection string) (Proposal, error) {
	if s.studyactions == nil || s.flashcards == nil || s.quizzes == nil {
		return Proposal{}, ErrStudyToolsNotReady
	}

	modelID := ai.RecommendForHost().ChatModel

	switch kind {
	case ActionSummarizeSelection:
		return s.proposeStudyArtifact(ctx, noteID, kind, modelID, selection, s.studyactions.SummarizeSelection)
	case ActionExplainSelection:
		return s.proposeStudyArtifact(ctx, noteID, kind, modelID, selection, s.studyactions.ExplainSelection)
	case ActionDraftFlashcards:
		return s.proposeDraftFlashcards(ctx, noteID, modelID, selection)
	case ActionStartQuiz:
		return s.proposeStartQuiz(noteID)
	default:
		if s.logger != nil {
			s.logger.Warn("chat action rejected", "reason", "unknown action", "note_id", noteID, "kind", kind)
		}
		return Proposal{}, ErrUnknownAction
	}
}

func (s *Service) ConfirmFlashcards(ctx context.Context, noteID, proposalID int64) error {
	if s.studyactions == nil || s.flashcards == nil {
		return ErrStudyToolsNotReady
	}

	artifact, err := s.studyactions.Get(proposalID)
	if err != nil {
		return err
	}
	if artifact.NoteID != noteID {
		return fmt.Errorf("flashcard draft does not belong to note")
	}
	if artifact.Kind != studyactions.KindFlashcardDraft {
		return fmt.Errorf("artifact is not a flashcard draft")
	}

	pairs, err := parseFlashcardPairs(artifact.Markdown)
	if err != nil {
		return err
	}

	if s.logger != nil {
		s.logger.Info("chat flashcard confirm started", "note_id", noteID, "proposal_id", proposalID, "count", len(pairs))
	}

	for _, pair := range pairs {
		if _, err := s.flashcards.Create(noteID, pair.Front, pair.Back); err != nil {
			if s.logger != nil {
				s.logger.Error("chat flashcard confirm failed", "note_id", noteID, "proposal_id", proposalID, "err", err)
			}
			return fmt.Errorf("confirm flashcards: %w", err)
		}
	}

	if s.logger != nil {
		s.logger.Info("chat flashcard confirm finished", "note_id", noteID, "proposal_id", proposalID, "count", len(pairs))
	}

	return nil
}

type studyArtifactFunc func(ctx context.Context, noteID int64, modelID, selection string) (studyactions.Artifact, error)

func (s *Service) proposeStudyArtifact(ctx context.Context, noteID int64, kind, modelID, selection string, run studyArtifactFunc) (Proposal, error) {
	if s.logger != nil {
		s.logger.Info("chat action started", "kind", kind, "note_id", noteID, "model", modelID)
	}

	artifact, err := run(ctx, noteID, modelID, selection)
	if err != nil {
		if s.logger != nil {
			s.logger.Error("chat action failed", "kind", kind, "note_id", noteID, "model", modelID, "err", err)
		}
		return Proposal{}, err
	}

	if s.logger != nil {
		s.logger.Info("chat action finished", "kind", kind, "note_id", noteID, "model", modelID, "artifact_id", artifact.ID)
	}

	return Proposal{
		ID:       artifact.ID,
		NoteID:   noteID,
		Kind:     kind,
		Markdown: artifact.Markdown,
	}, nil
}

func (s *Service) proposeDraftFlashcards(ctx context.Context, noteID int64, modelID, selection string) (Proposal, error) {
	document := strings.TrimSpace(selection)
	if document == "" {
		note, err := s.notes.Get(noteID)
		if err != nil {
			return Proposal{}, err
		}
		document = strings.TrimSpace(note.BodyMarkdown)
	}

	if s.logger != nil {
		s.logger.Info("chat action started", "kind", ActionDraftFlashcards, "note_id", noteID, "model", modelID)
	}

	artifact, err := s.studyactions.DraftFlashcards(ctx, noteID, modelID, document)
	if err != nil {
		if s.logger != nil {
			s.logger.Error("chat action failed", "kind", ActionDraftFlashcards, "note_id", noteID, "model", modelID, "err", err)
		}
		return Proposal{}, err
	}

	if s.logger != nil {
		s.logger.Info("chat action finished", "kind", ActionDraftFlashcards, "note_id", noteID, "model", modelID, "artifact_id", artifact.ID)
	}

	return Proposal{
		ID:       artifact.ID,
		NoteID:   noteID,
		Kind:     ActionDraftFlashcards,
		Markdown: artifact.Markdown,
	}, nil
}

func (s *Service) proposeStartQuiz(noteID int64) (Proposal, error) {
	if s.logger != nil {
		s.logger.Info("chat action started", "kind", ActionStartQuiz, "note_id", noteID)
	}

	result, err := s.quizzes.Start(noteID)
	if err != nil {
		if s.logger != nil {
			s.logger.Error("chat action failed", "kind", ActionStartQuiz, "note_id", noteID, "err", err)
		}
		return Proposal{}, err
	}

	if s.logger != nil {
		s.logger.Info("chat action finished", "kind", ActionStartQuiz, "note_id", noteID, "attempt_id", result.Attempt.ID)
	}

	return Proposal{
		NoteID: noteID,
		Kind:   ActionStartQuiz,
		Quiz:   &result,
	}, nil
}

type flashcardPair struct {
	Front string
	Back  string
}

func parseFlashcardPairs(markdown string) ([]flashcardPair, error) {
	lines := strings.Split(strings.ReplaceAll(markdown, "\r\n", "\n"), "\n")
	pairs := make([]flashcardPair, 0)
	var pendingFront string
	hasFront := false

	for _, line := range lines {
		trimmed := strings.TrimSpace(line)
		if strings.HasPrefix(trimmed, "Q:") {
			if hasFront {
				return nil, fmt.Errorf("flashcard draft missing answer for question")
			}
			pendingFront = strings.TrimSpace(strings.TrimPrefix(trimmed, "Q:"))
			hasFront = true
			continue
		}
		if strings.HasPrefix(trimmed, "A:") {
			if !hasFront {
				continue
			}
			back := strings.TrimSpace(strings.TrimPrefix(trimmed, "A:"))
			if pendingFront == "" || back == "" {
				return nil, fmt.Errorf("flashcard draft has empty question or answer")
			}
			pairs = append(pairs, flashcardPair{Front: pendingFront, Back: back})
			pendingFront = ""
			hasFront = false
		}
	}

	if hasFront {
		return nil, fmt.Errorf("flashcard draft missing answer for question")
	}
	if len(pairs) == 0 {
		return nil, fmt.Errorf("flashcard draft has no cards")
	}
	return pairs, nil
}
