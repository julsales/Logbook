package enemstudy

import (
	"database/sql"
	"fmt"
	"strings"
)

// DerivedQuestion is one persisted question tied to the note it was generated
// for: model output (synthetic), or the original ENEM question when no
// candidate passed.
type DerivedQuestion struct {
	ID             int64    `json:"id"`
	NoteID         int64    `json:"noteId"`
	BaseQuestionID string   `json:"baseQuestionId"`
	Area           string   `json:"area"`
	Model          string   `json:"model"`
	Question       string   `json:"question"`
	Answer         string   `json:"answer"`
	PInvalid       *float64 `json:"pInvalid"`
	FilterDecision Decision `json:"filterDecision"`
	FilterModel    string   `json:"filterModel,omitempty"`
	FlashcardID    int64    `json:"flashcardId,omitempty"`
	Synthetic      bool     `json:"synthetic"`
	CreatedAt      string   `json:"createdAt"`
}

type database interface {
	Exec(query string, args ...any) (sql.Result, error)
	Query(query string, args ...any) (*sql.Rows, error)
}

const selectColumns = `id, note_id, base_question_id, area, model, question, answer, p_invalid, filter_decision, COALESCE(filter_model, ''), COALESCE(flashcard_id, 0), created_at`

// replaceForBase drops the pending (not yet confirmed) rows of one base
// question for a note before a regeneration, so repeated runs do not pile up.
func replaceForBase(db database, noteID int64, baseID string, rows []DerivedQuestion) error {
	if _, err := db.Exec(`DELETE FROM enem_derived_questions WHERE note_id = ? AND base_question_id = ? AND flashcard_id IS NULL`, noteID, baseID); err != nil {
		return fmt.Errorf("replace derived questions: %w", err)
	}
	for _, row := range rows {
		// An original already turned into a card is not offered a second time.
		if _, err := db.Exec(
			`INSERT INTO enem_derived_questions (note_id, base_question_id, area, model, question, answer, p_invalid, filter_decision, filter_model)
			 SELECT ?, ?, ?, ?, ?, ?, ?, ?, NULLIF(?, '')
			 WHERE ? <> ? OR NOT EXISTS (SELECT 1 FROM enem_derived_questions WHERE note_id = ? AND base_question_id = ? AND model = ?)`,
			noteID, baseID, row.Area, row.Model, row.Question, row.Answer, row.PInvalid, string(row.FilterDecision), row.FilterModel,
			row.Model, originalModel, noteID, baseID, originalModel,
		); err != nil {
			return fmt.Errorf("insert derived question: %w", err)
		}
	}
	return nil
}

// listUsable returns the note's approved and unfiltered questions, newest first.
func listUsable(db database, noteID int64) ([]DerivedQuestion, error) {
	return list(db, `SELECT `+selectColumns+` FROM enem_derived_questions WHERE note_id = ? AND filter_decision <> 'rejected' ORDER BY id DESC`, noteID)
}

// listPending returns the given ids that belong to noteID, are not rejected,
// and have not become flashcards yet.
func listPending(db database, noteID int64, ids []int64) ([]DerivedQuestion, error) {
	if len(ids) == 0 {
		return []DerivedQuestion{}, nil
	}
	args := []any{noteID}
	for _, id := range ids {
		args = append(args, id)
	}
	query := `SELECT ` + selectColumns + ` FROM enem_derived_questions WHERE note_id = ? AND filter_decision <> 'rejected' AND flashcard_id IS NULL AND id IN (?` + strings.Repeat(",?", len(ids)-1) + `) ORDER BY id ASC`
	return list(db, query, args...)
}

func list(db database, query string, args ...any) ([]DerivedQuestion, error) {
	rows, err := db.Query(query, args...)
	if err != nil {
		return nil, fmt.Errorf("list derived questions: %w", err)
	}
	defer rows.Close()
	out := make([]DerivedQuestion, 0)
	for rows.Next() {
		var q DerivedQuestion
		var decision string
		if err := rows.Scan(&q.ID, &q.NoteID, &q.BaseQuestionID, &q.Area, &q.Model, &q.Question, &q.Answer, &q.PInvalid, &decision, &q.FilterModel, &q.FlashcardID, &q.CreatedAt); err != nil {
			return nil, fmt.Errorf("scan derived question: %w", err)
		}
		q.FilterDecision = Decision(decision)
		q.Synthetic = q.Model != originalModel
		out = append(out, q)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("iterate derived questions: %w", err)
	}
	return out, nil
}

func linkFlashcard(db database, id, flashcardID int64) error {
	if _, err := db.Exec(`UPDATE enem_derived_questions SET flashcard_id = ? WHERE id = ?`, flashcardID, id); err != nil {
		return fmt.Errorf("link derived question to flashcard: %w", err)
	}
	return nil
}
