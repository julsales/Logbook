package chat

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"strings"
	"time"
	"unicode"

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

	switch kind {
	case ActionSummarizeSelection, ActionExplainSelection, ActionDraftFlashcards, ActionStartQuiz:
	default:
		if s.logger != nil {
			s.logger.Warn("chat action rejected", "reason", "unknown action", "note_id", noteID)
		}
		return Proposal{}, ErrUnknownAction
	}

	run := func(jobCtx context.Context) (Proposal, error) {
		modelID := ai.AllowedChatModels()[0]
		switch kind {
		case ActionSummarizeSelection:
			return s.proposeStudyArtifact(jobCtx, noteID, kind, modelID, selection, s.studyactions.SummarizeSelection)
		case ActionExplainSelection:
			return s.proposeStudyArtifact(jobCtx, noteID, kind, modelID, selection, s.studyactions.ExplainSelection)
		case ActionDraftFlashcards:
			return s.proposeDraftFlashcards(jobCtx, noteID, modelID, selection)
		default:
			return s.proposeStartQuiz(noteID)
		}
	}
	if s.jobs == nil {
		return run(ctx)
	}
	return s.runTrackedAction(run)
}

func (s *Service) runTrackedAction(run func(context.Context) (Proposal, error)) (Proposal, error) {
	if _, err := s.currentWorkspace(); err != nil {
		return Proposal{}, err
	}
	type result struct {
		proposal Proposal
		err      error
	}
	done := make(chan result, 1)
	_, err := s.jobs.Start("chat", "action", func(parent context.Context, _ func(int, int, string)) (string, error) {
		ctx, cancel := context.WithTimeout(parent, 2*time.Minute)
		defer cancel()
		proposal, err := run(ctx)
		done <- result{proposal: proposal, err: err}
		if err != nil {
			return "", errors.New("chat action failed")
		}
		return "", nil
	})
	if err != nil {
		return Proposal{}, err
	}
	completed := <-done
	return completed.proposal, completed.err
}

func (s *Service) ConfirmFlashcards(ctx context.Context, noteID, proposalID int64) error {
	if s.studyactions == nil || s.flashcards == nil {
		return ErrStudyToolsNotReady
	}

	current, err := s.currentWorkspace()
	if err != nil {
		return err
	}
	db := current.DB()

	artifact, err := s.studyactions.GetOn(db, proposalID)
	if err != nil {
		if errors.Is(err, studyactions.ErrNotFound) {
			return ErrAlreadyConfirmed
		}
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

	drafts := make([]flashcards.CardDraft, len(pairs))
	for i, pair := range pairs {
		drafts[i] = flashcards.CardDraft{Front: pair.Front, Back: pair.Back}
	}
	_, err = s.flashcards.CreateManyThenOn(db, noteID, drafts, func(tx *sql.Tx) error {
		if err := s.studyactions.DeleteInTx(tx, proposalID, noteID, studyactions.KindFlashcardDraft); err != nil {
			if errors.Is(err, studyactions.ErrNotFound) {
				return ErrAlreadyConfirmed
			}
			return err
		}
		return nil
	})
	if err != nil {
		if s.logger != nil {
			s.logger.Error("chat flashcard confirm failed", "note_id", noteID, "proposal_id", proposalID)
		}
		if errors.Is(err, ErrAlreadyConfirmed) {
			return err
		}
		return fmt.Errorf("confirm flashcards: %w", err)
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
			s.logger.Error("chat action failed", "kind", kind, "note_id", noteID, "model", modelID)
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
			s.logger.Error("chat action failed", "kind", ActionDraftFlashcards, "note_id", noteID, "model", modelID)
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
			s.logger.Error("chat action failed", "kind", ActionStartQuiz, "note_id", noteID)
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
	var front, back string
	hasFront, hasBack := false, false

	flush := func() error {
		if !hasFront && !hasBack {
			return nil
		}
		if !hasFront || !hasBack {
			return fmt.Errorf("flashcard draft missing question or answer")
		}
		trimmedFront := strings.TrimSpace(front)
		trimmedBack := strings.TrimSpace(back)
		if trimmedFront == "" || trimmedBack == "" {
			return fmt.Errorf("flashcard draft has empty question or answer")
		}
		pairs = append(pairs, flashcardPair{Front: trimmedFront, Back: trimmedBack})
		front, back = "", ""
		hasFront, hasBack = false, false
		return nil
	}

	appendText := func(dest *string, text string) {
		if *dest == "" {
			*dest = text
			return
		}
		*dest += "\n" + text
	}

	for _, line := range lines {
		label, text, labeled := flashcardLineLabel(line)
		switch {
		case labeled && (label == 'Q' || label == 'q'):
			if hasFront && !hasBack {
				return nil, fmt.Errorf("flashcard draft missing answer for question")
			}
			if err := flush(); err != nil {
				return nil, err
			}
			front = text
			hasFront = true
		case labeled && (label == 'A' || label == 'a'):
			if !hasFront {
				continue
			}
			if hasBack {
				appendText(&back, text)
				continue
			}
			back = text
			hasBack = true
		case hasBack:
			appendText(&back, strings.TrimSpace(line))
		case hasFront:
			appendText(&front, strings.TrimSpace(line))
		}
	}

	if err := flush(); err != nil {
		return nil, err
	}
	if len(pairs) == 0 {
		return nil, fmt.Errorf("flashcard draft has no cards")
	}
	return pairs, nil
}

func flashcardLineLabel(line string) (label byte, text string, ok bool) {
	s := strings.TrimSpace(line)
	if s == "" {
		return 0, "", false
	}
	switch {
	case strings.HasPrefix(s, "- "):
		s = strings.TrimSpace(s[2:])
	case strings.HasPrefix(s, "* "):
		s = strings.TrimSpace(s[2:])
	case strings.HasPrefix(s, "• "):
		s = strings.TrimSpace(s[2:])
	}
	s = trimLeadingListIndex(s)
	s = strings.TrimPrefix(s, "**")
	if len(s) < 2 {
		return 0, "", false
	}
	c := s[0]
	if c != 'Q' && c != 'q' && c != 'A' && c != 'a' {
		return 0, "", false
	}
	rest := strings.TrimSpace(s[1:])
	rest = strings.TrimPrefix(rest, "**")
	rest = strings.TrimSpace(rest)
	if !strings.HasPrefix(rest, ":") {
		return 0, "", false
	}
	text = strings.TrimSpace(rest[1:])
	text = strings.TrimPrefix(text, "**")
	text = strings.TrimSuffix(text, "**")
	text = strings.TrimSpace(text)
	return c, text, true
}

func trimLeadingListIndex(s string) string {
	i := 0
	for i < len(s) && unicode.IsDigit(rune(s[i])) {
		i++
	}
	if i == 0 || i >= len(s) {
		return s
	}
	if s[i] != '.' && s[i] != ')' {
		return s
	}
	rest := strings.TrimSpace(s[i+1:])
	if rest == "" {
		return s
	}
	return rest
}
