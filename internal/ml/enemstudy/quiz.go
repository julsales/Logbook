package enemstudy

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"strings"

	"logbook/internal/ml/derived"
	"logbook/internal/ml/enem"
	"logbook/internal/notes"
	"logbook/internal/quizgen"
	"logbook/internal/quizzes"
)

// QuizAvailable reports whether ENEM quizzes can be generated: only with the
// ENEM model installed.
func (s *Service) QuizAvailable() bool {
	status, err := s.ModelStatus()
	return err == nil && status.Installed
}

// StartQuizGeneration generates an ENEM quiz draft for noteID in a background
// job, with the ENEM sibling-question generator (internal/ml/derived) and the
// RF06 filter. Every question is multiple choice. The result arrives through
// quizgen.EventGenerationDone / quizgen.EventGenerationError, the events of
// the general quiz generation.
func (s *Service) StartQuizGeneration(noteID int64, modelID string) (string, error) {
	return s.startNoteJob(noteID, modelID, "quiz", func(ctx context.Context, id string, checking plan, db *sql.DB, note notes.Note, emit func(int, int, string)) (string, error) {
		preview, rejected, err := s.generateQuiz(ctx, db, note, modelID, checking, emit)
		if err != nil {
			s.logFailure("quiz", err)
			s.emitEvent(quizgen.EventGenerationError, quizgen.GenerationError{JobID: id, NoteID: noteID, Kind: quizzes.KindENEM, Message: publicMessage(err)})
			return "", err
		}
		s.emitEvent(quizgen.EventGenerationDone, quizgen.GenerationDone{JobID: id, NoteID: noteID, Kind: quizzes.KindENEM, Draft: preview, Rejected: rejected})
		return fmt.Sprintf("%d questions", len(preview.Items)), nil
	})
}

// generateQuiz returns the draft and how many derived questions were left
// out of it: rejected by the RF06 filter or dropped by the quiz checks.
func (s *Service) generateQuiz(ctx context.Context, db *sql.DB, note notes.Note, modelID string, checking plan, emit func(int, int, string)) (quizzes.DraftPreview, int, error) {
	done, candidates, err := s.generate(ctx, db, note, modelID, checking, emit)
	if err != nil {
		return quizzes.DraftPreview{}, 0, err
	}
	rejected := done.Rejected + candidates.dropped
	items := candidates.items
	if len(items) == 0 {
		return quizzes.DraftPreview{}, rejected, errors.New("the model produced no usable ENEM questions")
	}
	if len(items) > quizSize {
		items = items[:quizSize]
	}
	preview, err := s.quizzes.CreateDraftOn(db, note.ID, enemQuizTitle(note.Title), quizzes.KindENEM, items)
	if err != nil {
		return quizzes.DraftPreview{}, rejected, err
	}
	return preview, rejected + len(items) - len(preview.Items), nil
}

// quizItem turns a derived pair into a multiple-choice item with its key
// marked correct, keeping the ENEM base text (texto-base) above the derived
// command. Pairs that fail the quiz checks, or repeat the base ENEM stem or
// command word for word, are left out.
func quizItem(pair derived.Pair, base enem.Question) (quizzes.ItemInput, bool) {
	_, baseCommand := derived.SplitStem(base.Stem)
	if quizzes.SamePrompt(pair.Question, base.Stem) || (baseCommand != "" && quizzes.SamePrompt(pair.Question, baseCommand)) {
		return quizzes.ItemInput{}, false
	}
	key := strings.Index("ABCDE", pair.Key)
	if pair.Key == "" || key < 0 || key >= len(pair.Alternatives) {
		return quizzes.ItemInput{}, false
	}
	alternatives := make([]quizzes.Alternative, len(pair.Alternatives))
	for i, text := range pair.Alternatives {
		alternatives[i] = quizzes.Alternative{Text: text, Correct: i == key}
	}
	// Check the derived command itself for answer leaks before prepending the
	// ENEM base passage, whose text may legitimately mention terms from the options.
	if _, err := quizzes.ValidateGenerated(quizzes.ItemInput{
		Type:         quizzes.ItemMultipleChoice,
		Prompt:       pair.Question,
		Alternatives: alternatives,
		Area:         string(base.Area),
		Origin:       quizzes.OriginGenerated,
	}); err != nil {
		return quizzes.ItemInput{}, false
	}
	item, err := quizzes.NormalizeItem(quizzes.ItemInput{
		Type:         quizzes.ItemMultipleChoice,
		Prompt:       derived.ComposeStem(base.Stem, pair.Question),
		Alternatives: alternatives,
		Area:         string(base.Area),
		Origin:       quizzes.OriginGenerated,
	})
	return item, err == nil
}

// originalItem is the ENEM question itself as a multiple-choice item. It is
// not model output, so only the size limits of a quiz item apply.
func originalItem(base enem.Question) (quizzes.ItemInput, bool) {
	alternatives := make([]quizzes.Alternative, len(base.Alternatives))
	for i, text := range base.Alternatives {
		alternatives[i] = quizzes.Alternative{Text: text, Correct: i < len(enem.AlternativeLetters) && enem.AlternativeLetters[i] == base.AnswerKey}
	}
	item, err := quizzes.NormalizeItem(quizzes.ItemInput{
		Type:         quizzes.ItemMultipleChoice,
		Prompt:       base.Stem,
		Alternatives: alternatives,
		Area:         string(base.Area),
		Origin:       quizzes.OriginENEM,
	})
	return item, err == nil
}

func enemQuizTitle(noteTitle string) string {
	title := []rune(strings.TrimSpace(noteTitle))
	if len(title) == 0 {
		return "ENEM quiz"
	}
	const prefix = "ENEM: "
	if limit := quizzes.MaxTitleRunes - len(prefix); len(title) > limit {
		title = title[:limit]
	}
	return prefix + string(title)
}
