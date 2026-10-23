package quizzes

import (
	"database/sql"
	"fmt"
	"html"
	"regexp"
	"strings"
	"time"
	"unicode"

	"github.com/yuin/goldmark"
	"github.com/yuin/goldmark/ast"
	"github.com/yuin/goldmark/text"
	"github.com/yuin/goldmark/util"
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

// offlineFallbackFromNoteBody builds deterministic one-word practice questions
// from the note body when no typed model proposal is being confirmed. Fenced
// code is ignored. The accepted answer is never readable from the prompt under
// the same comparison used to score an attempt.
func offlineFallbackFromNoteBody(body string) []generatedQuestion {
	body = strings.ReplaceAll(body, "\r\n", "\n")
	questions := make([]generatedQuestion, 0, 10)
	seen := make(map[string]bool)
	for _, line := range practiceLines(body) {
		question, ok := clozeLine(line)
		if !ok || seen[question.Prompt] {
			continue
		}
		seen[question.Prompt] = true
		questions = append(questions, question)
		if len(questions) == 10 {
			break
		}
	}
	return questions
}

func practiceLines(body string) []string {
	lines := make([]string, 0)
	var fenceChar byte
	fenceLength := 0
	for _, line := range strings.Split(body, "\n") {
		trimmed := strings.TrimSpace(line)
		if len(trimmed) >= 3 && (trimmed[0] == '`' || trimmed[0] == '~') {
			run := 0
			for run < len(trimmed) && trimmed[run] == trimmed[0] {
				run++
			}
			if fenceLength == 0 && run >= 3 {
				fenceChar, fenceLength = trimmed[0], run
				continue
			}
			if fenceLength > 0 && trimmed[0] == fenceChar && run >= fenceLength && strings.TrimSpace(trimmed[run:]) == "" {
				fenceLength = 0
				continue
			}
		}
		if fenceLength > 0 || trimmed == "" || headingPattern.MatchString(trimmed) {
			continue
		}
		if match := bulletPattern.FindStringSubmatch(trimmed); match != nil {
			lines = append(lines, match[1])
			continue
		}
		lines = append(lines, trimmed)
	}
	return lines
}

func clozeLine(line string) (generatedQuestion, bool) {
	fields := strings.Fields(stripMarkup(line))
	if len(fields) < 3 {
		return generatedQuestion{}, false
	}
	// Bound full-line copies and scans even when every candidate leaks its answer.
	attempts := 0
	for i := len(fields) - 1; i >= 0 && attempts < 16; i-- {
		word := strings.Trim(fields[i], ".,;:!?\"'()[]")
		if len([]rune(word)) < 4 {
			continue
		}
		attempts++
		masked := append([]string(nil), fields...)
		masked[i] = "____"
		prompt := truncateKeepingBlank("Fill in the missing word: "+strings.Join(masked, " "), 160)
		if !strings.Contains(prompt, "____") || answerAppearsInPrompt(prompt, word) {
			continue
		}
		return generatedQuestion{Prompt: prompt, Answer: word}, true
	}
	return generatedQuestion{}, false
}

func stripMarkup(line string) string {
	// Plain prose needs no Markdown tree, including long repeated-word lines.
	if !strings.ContainsAny(line, "*_`[<\\&") {
		return line
	}
	source := []byte(line)
	document := goldmark.DefaultParser().Parse(text.NewReader(source))
	var visible strings.Builder
	_ = ast.Walk(document, func(node ast.Node, entering bool) (ast.WalkStatus, error) {
		if !entering {
			return ast.WalkContinue, nil
		}
		switch n := node.(type) {
		case *ast.Text:
			value := string(n.Segment.Value(source))
			if n.IsRaw() {
				visible.WriteString(value)
			} else {
				visible.WriteString(html.UnescapeString(string(util.UnescapePunctuations([]byte(value)))))
			}
			if n.SoftLineBreak() || n.HardLineBreak() {
				visible.WriteByte(' ')
			}
		case *ast.String:
			visible.Write(n.Value)
		case *ast.AutoLink:
			visible.Write(n.Label(source))
		}
		return ast.WalkContinue, nil
	})
	return visible.String()
}

func answerAppearsInPrompt(prompt, answer string) bool {
	promptNorm := normalizeAnswer(prompt)
	answerNorm := normalizeAnswer(stripMarkup(answer))
	if answerNorm == "" {
		return true
	}
	if strings.Contains(promptNorm, answerNorm) {
		return true
	}
	strippedPrompt := stripPunctuation(promptNorm)
	strippedAnswer := stripPunctuation(answerNorm)
	return strippedAnswer != "" && strings.Contains(strippedPrompt, strippedAnswer)
}

func stripPunctuation(value string) string {
	return strings.Map(func(r rune) rune {
		if unicode.IsPunct(r) || unicode.IsSymbol(r) {
			return -1
		}
		return r
	}, value)
}

func truncateKeepingBlank(value string, max int) string {
	runes := []rune(value)
	if len(runes) <= max {
		return value
	}
	blankAt := strings.Index(value, "____")
	if blankAt < 0 || max < 5 {
		return truncateRunes(value, max)
	}
	blankRune := len([]rune(value[:blankAt]))
	end := blankRune + len([]rune("____"))
	if extra := len(runes) - end; extra > 0 {
		if extra > 12 {
			extra = 12
		}
		end += extra
	}
	if end > len(runes) {
		end = len(runes)
	}
	start := end - (max - 1)
	if start < 0 {
		start = 0
	}
	if start > blankRune {
		start = blankRune
	}
	snippet := string(runes[start:end])
	if start > 0 {
		return "…" + snippet
	}
	return snippet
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
