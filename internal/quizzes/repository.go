package quizzes

import (
	"database/sql"
	"fmt"
	"regexp"
	"strings"
	"time"
)

var (
	headingPattern = regexp.MustCompile(`(?m)^#{1,6}\s+(.+)$`)
	bulletPattern  = regexp.MustCompile(`(?m)^\s*[-*+]\s+(.+)$`)
)

type quizDatabase interface {
	Exec(query string, args ...any) (sql.Result, error)
	Query(query string, args ...any) (*sql.Rows, error)
	QueryRow(query string, args ...any) *sql.Row
}

type repository struct {
	db quizDatabase
}

func newRepository(db quizDatabase) *repository {
	return &repository{db: db}
}

func (r *repository) createAttempt(noteID int64, total int) (Attempt, error) {
	result, err := r.db.Exec(
		`INSERT INTO quiz_attempts (note_id, score, total, completed_at) VALUES (?, 0, ?, '')`,
		noteID, total,
	)
	if err != nil {
		return Attempt{}, fmt.Errorf("insert quiz attempt: %w", err)
	}
	id, err := result.LastInsertId()
	if err != nil {
		return Attempt{}, fmt.Errorf("resolve quiz attempt id: %w", err)
	}
	return Attempt{ID: id, NoteID: noteID, Score: 0, Total: total}, nil
}

func (r *repository) insertQuestion(attemptID int64, prompt, answer string, sortOrder int) (Question, error) {
	result, err := r.db.Exec(
		`INSERT INTO quiz_questions (attempt_id, prompt, answer, user_answer, correct, sort_order) VALUES (?, ?, ?, '', 0, ?)`,
		attemptID, prompt, answer, sortOrder,
	)
	if err != nil {
		return Question{}, fmt.Errorf("insert quiz question: %w", err)
	}
	id, err := result.LastInsertId()
	if err != nil {
		return Question{}, fmt.Errorf("resolve quiz question id: %w", err)
	}
	return Question{ID: id, AttemptID: attemptID, Prompt: prompt, Answer: answer, SortOrder: sortOrder}, nil
}

func (r *repository) getAttempt(id int64) (Attempt, error) {
	var attempt Attempt
	err := r.db.QueryRow(
		`SELECT id, note_id, score, total, COALESCE(completed_at, '') FROM quiz_attempts WHERE id = ?`,
		id,
	).Scan(&attempt.ID, &attempt.NoteID, &attempt.Score, &attempt.Total, &attempt.CompletedAt)
	if err != nil {
		return Attempt{}, fmt.Errorf("get quiz attempt: %w", err)
	}
	return attempt, nil
}

func (r *repository) listQuestions(attemptID int64) ([]Question, error) {
	rows, err := r.db.Query(
		`SELECT id, attempt_id, prompt, answer, COALESCE(user_answer, ''), correct, sort_order FROM quiz_questions WHERE attempt_id = ? ORDER BY sort_order ASC, id ASC`,
		attemptID,
	)
	if err != nil {
		return nil, fmt.Errorf("list quiz questions: %w", err)
	}
	defer rows.Close()

	questions := make([]Question, 0)
	for rows.Next() {
		var q Question
		var correct int
		if err := rows.Scan(&q.ID, &q.AttemptID, &q.Prompt, &q.Answer, &q.UserAnswer, &correct, &q.SortOrder); err != nil {
			return nil, fmt.Errorf("scan quiz question: %w", err)
		}
		q.Correct = correct != 0
		questions = append(questions, q)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("iterate quiz questions: %w", err)
	}
	return questions, nil
}

func (r *repository) submitAnswer(questionID int64, userAnswer string, correct bool) error {
	correctInt := 0
	if correct {
		correctInt = 1
	}
	if _, err := r.db.Exec(
		`UPDATE quiz_questions SET user_answer = ?, correct = ? WHERE id = ?`,
		strings.TrimSpace(userAnswer), correctInt, questionID,
	); err != nil {
		return fmt.Errorf("submit quiz answer: %w", err)
	}
	return nil
}

func (r *repository) completeAttempt(attemptID int64, score int) (Attempt, error) {
	now := time.Now().UTC().Format(time.RFC3339Nano)
	if _, err := r.db.Exec(
		`UPDATE quiz_attempts SET score = ?, completed_at = ? WHERE id = ?`,
		score, now, attemptID,
	); err != nil {
		return Attempt{}, fmt.Errorf("complete quiz attempt: %w", err)
	}
	attempt, err := r.getAttempt(attemptID)
	if err != nil {
		return Attempt{}, err
	}
	attempt.CompletedAt = now
	return attempt, nil
}

func (r *repository) listAttempts(noteID int64) ([]Attempt, error) {
	rows, err := r.db.Query(
		`SELECT id, note_id, score, total, COALESCE(completed_at, '') FROM quiz_attempts WHERE note_id = ? ORDER BY id DESC`,
		noteID,
	)
	if err != nil {
		return nil, fmt.Errorf("list quiz attempts: %w", err)
	}
	defer rows.Close()

	attempts := make([]Attempt, 0)
	for rows.Next() {
		var attempt Attempt
		if err := rows.Scan(&attempt.ID, &attempt.NoteID, &attempt.Score, &attempt.Total, &attempt.CompletedAt); err != nil {
			return nil, fmt.Errorf("scan quiz attempt: %w", err)
		}
		attempts = append(attempts, attempt)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("iterate quiz attempts: %w", err)
	}
	return attempts, nil
}

func (r *repository) getNoteBody(noteID int64) (string, error) {
	var body string
	err := r.db.QueryRow(`SELECT body_markdown FROM notes WHERE id = ?`, noteID).Scan(&body)
	if err != nil {
		return "", fmt.Errorf("get note body: %w", err)
	}
	return body, nil
}

type generatedQuestion struct {
	Prompt string
	Answer string
}

// offlineFallbackFromNoteBody builds deterministic practice questions from the
// note body when no typed model proposal is being confirmed. The accepted
// answer is never repeated in the prompt. It is not the quiz source of truth.
func offlineFallbackFromNoteBody(body string) []generatedQuestion {
	body = strings.ReplaceAll(body, "\r\n", "\n")
	questions := make([]generatedQuestion, 0)
	seen := make(map[string]bool)
	add := func(question generatedQuestion) {
		if question.Prompt == "" || question.Answer == "" || seen[question.Prompt] || answerAppearsInPrompt(question.Prompt, question.Answer) {
			return
		}
		seen[question.Prompt] = true
		questions = append(questions, question)
	}

	matches := headingPattern.FindAllStringSubmatchIndex(body, -1)
	for i, match := range matches {
		heading := strings.TrimSpace(body[match[2]:match[3]])
		sectionEnd := len(body)
		if i+1 < len(matches) {
			sectionEnd = matches[i+1][0]
		}
		answer := strings.TrimSpace(body[match[1]:sectionEnd])
		if heading == "" || answer == "" || strings.EqualFold(heading, answer) {
			continue
		}
		add(generatedQuestion{
			Prompt: "What does the note say about " + heading + "?",
			Answer: answer,
		})
	}

	if len(questions) == 0 {
		for _, match := range bulletPattern.FindAllStringSubmatch(body, -1) {
			question, ok := clozeBullet(match[1])
			if ok {
				add(question)
			}
		}
	}

	if len(questions) > 10 {
		questions = questions[:10]
	}
	return questions
}

func clozeBullet(line string) (generatedQuestion, bool) {
	fields := strings.Fields(strings.TrimSpace(line))
	if len(fields) < 4 {
		return generatedQuestion{}, false
	}
	blank := -1
	var answer string
	for i := len(fields) - 1; i >= 0; i-- {
		word := strings.Trim(fields[i], ".,;:!?\"'")
		if len([]rune(word)) < 4 {
			continue
		}
		if answerAppearsInPrompt(strings.Join(fields[:i], " "), word) {
			continue
		}
		blank = i
		answer = word
		break
	}
	if blank < 0 {
		return generatedQuestion{}, false
	}
	fields[blank] = "____"
	return generatedQuestion{
		Prompt: truncateRunes("Fill in the missing word: "+strings.Join(fields, " "), 160),
		Answer: answer,
	}, true
}

func answerAppearsInPrompt(prompt, answer string) bool {
	prompt = strings.ToLower(strings.TrimSpace(prompt))
	answer = strings.ToLower(strings.TrimSpace(answer))
	return answer != "" && strings.Contains(prompt, answer)
}

func truncateRunes(value string, max int) string {
	runes := []rune(value)
	if len(runes) <= max {
		return value
	}
	return strings.TrimSpace(string(runes[:max-1])) + "…"
}

func normalizeAnswer(value string) string {
	return strings.ToLower(strings.Join(strings.Fields(strings.TrimSpace(value)), " "))
}

func answersMatch(expected, actual string) bool {
	return normalizeAnswer(expected) == normalizeAnswer(actual)
}
