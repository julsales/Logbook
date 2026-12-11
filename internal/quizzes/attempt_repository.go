package quizzes

import (
	"database/sql"
	"errors"
	"fmt"
	"strings"
)

var (
	ErrItemNotFound      = errors.New("quiz question not found")
	ErrWrongQuestionType = errors.New("answer does not match the question type")
)

const attemptColumns = `id, COALESCE(quiz_id, 0), note_id, score, total, COALESCE(completed_at, '')`

func (r *repository) createAttempt(noteID, quizID int64, total int) (Attempt, error) {
	result, err := r.db.Exec(
		`INSERT INTO quiz_attempts (note_id, quiz_id, score, total, completed_at) VALUES (?, ?, 0, ?, '')`,
		noteID, quizID, total,
	)
	if err != nil {
		return Attempt{}, fmt.Errorf("insert quiz attempt: %w", err)
	}
	id, err := result.LastInsertId()
	if err != nil {
		return Attempt{}, fmt.Errorf("resolve quiz attempt id: %w", err)
	}
	return Attempt{ID: id, QuizID: quizID, NoteID: noteID, Total: total}, nil
}

// insertQuestion stores the snapshot of item as a question of attemptID.
func (r *repository) insertQuestion(attemptID int64, item Item, sortOrder int) (Question, error) {
	encoded, err := encodeAlternatives(item.Alternatives)
	if err != nil {
		return Question{}, err
	}
	result, err := r.db.Exec(
		`INSERT INTO quiz_questions (attempt_id, item_id, item_type, prompt, alternatives, answer, explanation, user_answer, chosen_index, correct, sort_order, enem_area, enem_origin) VALUES (?, ?, ?, ?, ?, ?, ?, '', -1, 0, ?, ?, ?)`,
		attemptID, item.ID, string(item.Type), item.Prompt, encoded, item.Answer, item.Explanation, sortOrder, item.Area, item.Origin,
	)
	if err != nil {
		return Question{}, fmt.Errorf("insert quiz question: %w", err)
	}
	id, err := result.LastInsertId()
	if err != nil {
		return Question{}, fmt.Errorf("resolve quiz question id: %w", err)
	}
	return Question{ID: id, AttemptID: attemptID, ItemID: item.ID, Type: item.Type, Prompt: item.Prompt, Alternatives: item.Alternatives, Answer: item.Answer, Explanation: item.Explanation, ChosenIndex: -1, SortOrder: sortOrder, Area: item.Area, Origin: item.Origin}, nil
}

func (r *repository) getAttempt(id int64) (Attempt, error) {
	var attempt Attempt
	err := r.db.QueryRow(`SELECT `+attemptColumns+` FROM quiz_attempts WHERE id = ?`, id).
		Scan(&attempt.ID, &attempt.QuizID, &attempt.NoteID, &attempt.Score, &attempt.Total, &attempt.CompletedAt)
	if errors.Is(err, sql.ErrNoRows) {
		return Attempt{}, errors.New("quiz attempt not found")
	}
	if err != nil {
		return Attempt{}, fmt.Errorf("get quiz attempt: %w", err)
	}
	return attempt, nil
}

func (r *repository) listQuestions(attemptID int64) ([]Question, error) {
	rows, err := r.db.Query(
		`SELECT id, attempt_id, COALESCE(item_id, 0), item_type, prompt, alternatives, answer, explanation, COALESCE(user_answer, ''), chosen_index, correct, sort_order, enem_area, enem_origin FROM quiz_questions WHERE attempt_id = ? ORDER BY sort_order ASC, id ASC`,
		attemptID,
	)
	if err != nil {
		return nil, fmt.Errorf("list quiz questions: %w", err)
	}
	defer rows.Close()

	questions := make([]Question, 0)
	for rows.Next() {
		var q Question
		var itemType, alternatives string
		var correct int
		if err := rows.Scan(&q.ID, &q.AttemptID, &q.ItemID, &itemType, &q.Prompt, &alternatives, &q.Answer, &q.Explanation, &q.UserAnswer, &q.ChosenIndex, &correct, &q.SortOrder, &q.Area, &q.Origin); err != nil {
			return nil, fmt.Errorf("scan quiz question: %w", err)
		}
		q.Type = ItemType(itemType)
		q.Correct = correct != 0
		if q.Alternatives, err = decodeAlternatives(alternatives); err != nil {
			return nil, err
		}
		questions = append(questions, q)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("iterate quiz questions: %w", err)
	}
	return questions, nil
}

func (r *repository) saveAnswer(questionID int64, userAnswer string, chosen int, correct bool) error {
	correctInt := 0
	if correct {
		correctInt = 1
	}
	if _, err := r.db.Exec(
		`UPDATE quiz_questions SET user_answer = ?, chosen_index = ?, correct = ? WHERE id = ?`,
		strings.TrimSpace(userAnswer), chosen, correctInt, questionID,
	); err != nil {
		return fmt.Errorf("submit quiz answer: %w", err)
	}
	return nil
}

func (r *repository) completeAttempt(attemptID int64, score int) (Attempt, error) {
	stamp := now()
	if _, err := r.db.Exec(`UPDATE quiz_attempts SET score = ?, completed_at = ? WHERE id = ?`, score, stamp, attemptID); err != nil {
		return Attempt{}, fmt.Errorf("complete quiz attempt: %w", err)
	}
	return r.getAttempt(attemptID)
}

func (r *repository) listAttempts(column string, id int64) ([]Attempt, error) {
	rows, err := r.db.Query(`SELECT `+attemptColumns+` FROM quiz_attempts WHERE `+column+` = ? ORDER BY id DESC`, id)
	if err != nil {
		return nil, fmt.Errorf("list quiz attempts: %w", err)
	}
	defer rows.Close()

	attempts := make([]Attempt, 0)
	for rows.Next() {
		var attempt Attempt
		if err := rows.Scan(&attempt.ID, &attempt.QuizID, &attempt.NoteID, &attempt.Score, &attempt.Total, &attempt.CompletedAt); err != nil {
			return nil, fmt.Errorf("scan quiz attempt: %w", err)
		}
		attempts = append(attempts, attempt)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("iterate quiz attempts: %w", err)
	}
	return attempts, nil
}
