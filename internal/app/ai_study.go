package app

import (
	"context"
	"errors"
	"time"

	"logbook/internal/studyactions"
	"logbook/internal/summaries"
)

// AIRequestTimeout bounds the whole action, including Ollama preflight, cold
// model loads, and body reads. Matches quizgen's generationTimeout.
const AIRequestTimeout = 4 * time.Minute

// AIStudy coordinates the synchronous Wails results with cancellable workspace jobs.
type AIStudy struct {
	ops       *Operations
	summaries *summaries.Service
	actions   *studyactions.Service
	emit      func(string, any)
	timeout   time.Duration
}

func NewAIStudy(ops *Operations, summaries *summaries.Service, actions *studyactions.Service, emit func(string, any)) *AIStudy {
	return &AIStudy{ops: ops, summaries: summaries, actions: actions, emit: emit, timeout: AIRequestTimeout}
}

func (a *AIStudy) GetNoteSummary(noteID int64) (summaries.Summary, error) {
	if a == nil || a.summaries == nil {
		return summaries.Summary{}, errors.New("summary service is not ready")
	}
	return a.summaries.Get(noteID)
}

func (a *AIStudy) ListNoteSummaries(noteID int64) ([]summaries.Summary, error) {
	if a == nil || a.summaries == nil {
		return nil, errors.New("summary service is not ready")
	}
	return a.summaries.List(noteID)
}

func (a *AIStudy) UpdateNoteSummary(noteID int64, markdown string) (summaries.Summary, error) {
	if a == nil || a.summaries == nil {
		return summaries.Summary{}, errors.New("summary service is not ready")
	}
	return a.summaries.Update(noteID, markdown)
}

func (a *AIStudy) UpdateSummary(summaryID int64, markdown string) (summaries.Summary, error) {
	if a == nil || a.summaries == nil {
		return summaries.Summary{}, errors.New("summary service is not ready")
	}
	return a.summaries.UpdateByID(summaryID, markdown)
}

func (a *AIStudy) GenerateNoteSummary(noteID int64, modelID string) (summaries.Summary, error) {
	if a == nil || a.summaries == nil {
		return summaries.Summary{}, errors.New("summary service is not ready")
	}
	return runAIStudy(a, "generate_summary", func(ctx context.Context) (summaries.Summary, error) {
		return a.summaries.Generate(ctx, noteID, modelID)
	})
}

// DraftNoteSummary writes a summary and returns it unsaved.
func (a *AIStudy) DraftNoteSummary(noteID int64, modelID string) (summaries.Summary, error) {
	if a == nil || a.summaries == nil {
		return summaries.Summary{}, errors.New("summary service is not ready")
	}
	return runAIStudy(a, "generate_summary", func(ctx context.Context) (summaries.Summary, error) {
		return a.summaries.Draft(ctx, noteID, modelID)
	})
}

func (a *AIStudy) SaveNoteSummary(noteID int64, markdown, sourceHash string) (summaries.Summary, error) {
	if a == nil || a.summaries == nil {
		return summaries.Summary{}, errors.New("summary service is not ready")
	}
	return a.summaries.Save(noteID, markdown, sourceHash)
}

func (a *AIStudy) SaveSelectionSummary(noteID int64, markdown string) (summaries.Summary, error) {
	if a == nil || a.summaries == nil {
		return summaries.Summary{}, errors.New("summary service is not ready")
	}
	return a.summaries.SaveSelection(noteID, markdown)
}

func (a *AIStudy) DeleteNoteSummary(noteID int64) error {
	if a == nil || a.summaries == nil {
		return errors.New("summary service is not ready")
	}
	return a.summaries.Delete(noteID)
}

func (a *AIStudy) DeleteSummary(summaryID int64) error {
	if a == nil || a.summaries == nil {
		return errors.New("summary service is not ready")
	}
	return a.summaries.DeleteByID(summaryID)
}

func (a *AIStudy) SummarizeSelection(noteID int64, modelID, selection string) (studyactions.Artifact, error) {
	if a == nil || a.actions == nil {
		return studyactions.Artifact{}, errors.New("study actions service is not ready")
	}
	return runAIStudy(a, "summarize_selection", func(ctx context.Context) (studyactions.Artifact, error) {
		return a.actions.SummarizeSelection(ctx, noteID, modelID, selection)
	})
}

func (a *AIStudy) ExplainSelection(noteID int64, modelID, selection string) (studyactions.Artifact, error) {
	if a == nil || a.actions == nil {
		return studyactions.Artifact{}, errors.New("study actions service is not ready")
	}
	return runAIStudy(a, "explain_selection", func(ctx context.Context) (studyactions.Artifact, error) {
		return a.actions.ExplainSelection(ctx, noteID, modelID, selection)
	})
}

func (a *AIStudy) DraftFlashcards(noteID int64, modelID, document string) (studyactions.Artifact, error) {
	if a == nil || a.actions == nil {
		return studyactions.Artifact{}, errors.New("study actions service is not ready")
	}
	return runAIStudy(a, "draft_flashcards", func(ctx context.Context) (studyactions.Artifact, error) {
		return a.actions.DraftFlashcards(ctx, noteID, modelID, document)
	})
}

func (a *AIStudy) progress(phase, status string) {
	if a.emit != nil {
		a.emit("ai:progress", map[string]string{"phase": phase, "status": status})
	}
}

func runAIStudy[T any](a *AIStudy, phase string, run func(context.Context) (T, error)) (T, error) {
	var zero T
	if a.ops == nil {
		return zero, errors.New("operations service is not ready")
	}
	type result struct {
		value T
		err   error
	}
	done := make(chan result, 1)
	_, err := a.ops.Start("ai", phase, func(parent context.Context, _ func(int, int, string)) (string, error) {
		ctx, cancel := context.WithTimeout(parent, a.timeout)
		defer cancel()
		a.progress(phase, "started")
		value, err := run(ctx)
		if ctx.Err() != nil {
			value, err = zero, ctx.Err()
		}
		if err != nil {
			a.progress(phase, "error")
		} else {
			a.progress(phase, "done")
		}
		done <- result{value, err}
		if err != nil {
			// Operations broadcasts errors. Never forward unconstrained completer errors there.
			return "", errors.New("AI action failed")
		}
		return "", nil
	})
	if err != nil {
		return zero, err
	}
	completed := <-done
	return completed.value, completed.err
}
