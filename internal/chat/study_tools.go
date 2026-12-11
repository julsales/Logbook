package chat

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"time"

	"logbook/internal/ai"
	"logbook/internal/quizzes"
	"logbook/internal/studytools"
)

var ErrWorkspaceChanged = errors.New("workspace changed during study tool generation")

// StudyToolTransport identifies the one protocol used by production chat
// actions. The transport is deliberately centralized so a later evaluation can
// switch it without creating protocol-specific persistence paths.
type StudyToolTransport string

const (
	// Structured schema is the current evaluated production default. Keep this
	// as a single switch: changing protocol must not change validation/persistence.
	StudyToolTransportToolCalling      StudyToolTransport = "tool_calling"
	StudyToolTransportStructuredSchema StudyToolTransport = "structured_schema"
)

// StudyToolClient is the protocol adapter seam. Both adapters return the same
// validated domain candidate and aggregate metrics only.
type StudyToolClient interface {
	ProposeWithToolCalling(context.Context, string, studytools.Kind, string) (studytools.Candidate, ai.Metrics, error)
	ProposeWithStructuredOutput(context.Context, string, studytools.Kind, string) (studytools.Candidate, ai.Metrics, error)
}

const typedActionTimeout = 4 * time.Minute

func (s *Service) SetTypedStudyTools(client StudyToolClient, tools *studytools.Service) {
	s.studyToolClient = client
	s.studyTools = tools
}

// SetStudyToolTransport changes the protocol adapter used by new jobs. Invalid
// values preserve the safe default rather than making a request ambiguous.
func (s *Service) SetStudyToolTransport(transport StudyToolTransport) {
	if transport == StudyToolTransportToolCalling || transport == StudyToolTransportStructuredSchema {
		s.studyToolTransport = transport
	}
}

// ProposeTypedAction generates a typed, pending proposal for flashcards or a
// quiz. It never persists cards/questions itself.
func (s *Service) ProposeTypedAction(ctx context.Context, noteID int64, modelID, kind, selection string) (studytools.Proposal, error) {
	if s.studyToolClient == nil || s.studyTools == nil {
		return studytools.Proposal{}, ErrStudyToolsNotReady
	}
	toolKind, err := typedStudyToolKind(kind)
	if err != nil {
		return studytools.Proposal{}, err
	}
	if err := ai.ValidateModelID(modelID); err != nil {
		return studytools.Proposal{}, err
	}
	initialWorkspace, err := s.currentWorkspace()
	if err != nil {
		return studytools.Proposal{}, err
	}
	input, err := s.studyToolInput(noteID, selection)
	if err != nil {
		return studytools.Proposal{}, err
	}
	if current, currentErr := s.currentWorkspace(); currentErr != nil {
		return studytools.Proposal{}, currentErr
	} else if current != initialWorkspace {
		return studytools.Proposal{}, ErrWorkspaceChanged
	}

	candidate, err := s.proposeTypedCandidate(ctx, modelID, toolKind, input)
	if err != nil {
		if s.logger != nil {
			s.logger.Error("chat study tool failed", "model", modelID, "note_id", noteID, "kind", kind)
		}
		return studytools.Proposal{}, err
	}
	if err := ctx.Err(); err != nil {
		return studytools.Proposal{}, err
	}
	current, err := s.currentWorkspace()
	if err != nil {
		return studytools.Proposal{}, err
	}
	if current != initialWorkspace {
		return studytools.Proposal{}, ErrWorkspaceChanged
	}
	return s.studyTools.ProposeFromInputOn(current.DB(), noteID, input, candidate)
}

// StartTypedAction starts model generation through the workspace operations
// job and returns before the model completes. The proposal is delivered in a
// typed chat:action:done event.
func (s *Service) StartTypedAction(ctx context.Context, noteID int64, modelID, kind, selection string) (string, error) {
	if s.jobs == nil {
		return "", errors.New("chat job starter is not configured")
	}
	if s.studyToolClient == nil || s.studyTools == nil {
		return "", ErrStudyToolsNotReady
	}
	if _, err := typedStudyToolKind(kind); err != nil {
		return "", err
	}
	if err := ai.ValidateModelID(modelID); err != nil {
		return "", err
	}
	if _, err := s.currentWorkspace(); err != nil {
		return "", err
	}
	_ = ctx // Operations owns cancellation on workspace close.

	idCh := make(chan string, 1)
	jobID, err := s.jobs.Start("chat", "study_tool", func(jobCtx context.Context, emit func(int, int, string)) (string, error) {
		// StartTypedAction sends the ID right after Start returns.
		id := <-idCh
		defer s.endAction(noteID, id)
		if jobCtx.Err() != nil {
			s.emitChatEvent(EventActionError, ActionErrorPayload{JobID: id, NoteID: noteID, Kind: kind, Message: "chat study tool failed"}, modelID, noteID)
			emit(1, 1, "chat study tool failed")
			return "", errors.New("chat study tool failed")
		}
		emit(0, 1, "chat study tool")
		runCtx, cancel := context.WithTimeout(jobCtx, typedActionTimeout)
		defer cancel()
		proposal, runErr := s.ProposeTypedAction(runCtx, noteID, modelID, kind, selection)
		if runErr != nil {
			s.emitChatEvent(EventActionError, ActionErrorPayload{JobID: id, NoteID: noteID, Kind: kind, Message: "chat study tool failed"}, modelID, noteID)
			emit(1, 1, "chat study tool failed")
			return "", errors.New("chat study tool failed")
		}
		s.emitChatEvent(EventActionDone, ActionDonePayload{
			JobID: id, ID: proposal.ID, NoteID: proposal.NoteID, Kind: kind,
			Proposal: &proposal,
		}, modelID, noteID)
		emit(1, 1, "chat study tool")
		return "", nil
	})
	if err != nil {
		return "", err
	}
	s.beginAction(noteID, jobID)
	idCh <- jobID
	return jobID, nil
}

// RunningAction returns the job of the study tool running for noteID, or ""
// when there is none, so a chat opened again shows it.
func (s *Service) RunningAction(noteID int64) string {
	s.actionsMu.Lock()
	defer s.actionsMu.Unlock()
	return s.actions[noteID]
}

func (s *Service) beginAction(noteID int64, jobID string) {
	s.actionsMu.Lock()
	defer s.actionsMu.Unlock()
	if s.actions == nil {
		s.actions = map[int64]string{}
	}
	s.actions[noteID] = jobID
}

// endAction forgets a study-tool job that ended, unless a later one replaced it.
func (s *Service) endAction(noteID int64, jobID string) {
	s.actionsMu.Lock()
	defer s.actionsMu.Unlock()
	if s.actions[noteID] == jobID {
		delete(s.actions, noteID)
	}
}

func (s *Service) DismissTypedProposal(ctx context.Context, noteID, proposalID int64) error {
	_ = ctx
	if s.studyTools == nil {
		return ErrStudyToolsNotReady
	}
	return s.studyTools.Dismiss(noteID, proposalID)
}

func (s *Service) ConfirmTypedFlashcards(ctx context.Context, noteID, proposalID int64) error {
	_ = ctx
	if s.studyTools == nil {
		return ErrStudyToolsNotReady
	}
	_, err := s.studyTools.ConfirmFlashcards(noteID, proposalID)
	return err
}

func (s *Service) StartTypedQuiz(ctx context.Context, noteID, proposalID int64) (quizzes.StartResult, error) {
	_ = ctx
	if s.studyTools == nil {
		return quizzes.StartResult{}, ErrStudyToolsNotReady
	}
	return s.studyTools.StartQuiz(noteID, proposalID)
}

func (s *Service) proposeTypedCandidate(ctx context.Context, modelID string, kind studytools.Kind, input string) (studytools.Candidate, error) {
	if s.studyToolTransport == StudyToolTransportToolCalling {
		candidate, _, err := s.studyToolClient.ProposeWithToolCalling(ctx, modelID, kind, input)
		return candidate, err
	}
	candidate, _, err := s.studyToolClient.ProposeWithStructuredOutput(ctx, modelID, kind, input)
	return candidate, err
}

func typedStudyToolKind(kind string) (studytools.Kind, error) {
	switch kind {
	case ActionDraftFlashcards:
		return studytools.KindFlashcards, nil
	case ActionStartQuiz:
		return studytools.KindQuiz, nil
	default:
		return "", ErrUnknownAction
	}
}

func (s *Service) studyToolInput(noteID int64, selection string) (string, error) {
	input := strings.TrimSpace(selection)
	if input != "" {
		return input, nil
	}
	if s.notes == nil {
		return "", ErrStudyToolsNotReady
	}
	note, err := s.notes.Get(noteID)
	if err != nil {
		return "", err
	}
	input = strings.TrimSpace(note.BodyMarkdown)
	if input == "" {
		return "", fmt.Errorf("study tool input is empty")
	}
	return input, nil
}
