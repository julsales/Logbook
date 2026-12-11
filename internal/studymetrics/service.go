// Package studymetrics reports how the student is doing across the whole
// workspace: reviews, quizzes and the days with study. It is descriptive and
// computed on demand; nothing here drives the scheduling.
package studymetrics

import (
	"database/sql"
	"fmt"
	"time"

	"logbook/internal/review"
	"logbook/internal/workspace"
)

// activityDays is how many days the activity covers, today included.
const activityDays = 14

const dayLayout = "2006-01-02"

// notTrashed keeps out what belongs to a note in the trash.
const notTrashed = ` NOT IN (SELECT id FROM notes WHERE trash_item_id IS NOT NULL)`

// Day is the number of reviews on one local date (YYYY-MM-DD).
type Day struct {
	Date    string `json:"date"`
	Reviews int    `json:"reviews"`
}

// Report is the student's general metrics. Rates are 0..1.
type Report struct {
	Cards         int `json:"cards"`
	ReviewedCards int `json:"reviewedCards"`
	Reviews       int `json:"reviews"`
	// Retention is the share of reviews recalled (rating != again).
	Retention float64 `json:"retention"`
	// MeanRetrievability is the mean FSRS recall probability now, over ReviewedCards.
	MeanRetrievability float64 `json:"meanRetrievability"`
	QuizzesDone        int     `json:"quizzesDone"`
	QuizAnswered       int     `json:"quizAnswered"`
	QuizCorrect        int     `json:"quizCorrect"`
	QuizAccuracy       float64 `json:"quizAccuracy"`
	// StudyDays counts the days with a review or a finished quiz; StreakDays
	// the consecutive ones up to today, or up to yesterday while today has none.
	StudyDays  int   `json:"studyDays"`
	StreakDays int   `json:"streakDays"`
	Activity   []Day `json:"activity"`
}

type workspaceProvider interface {
	Current() (*workspace.Workspace, error)
}

type Service struct {
	workspaces workspaceProvider
	scheduler  *review.Scheduler
	now        func() time.Time
}

func NewService(workspaces workspaceProvider) *Service {
	return &Service{workspaces: workspaces, scheduler: review.NewScheduler(), now: time.Now}
}

// Report computes the metrics of the open workspace.
func (s *Service) Report() (Report, error) {
	current, err := s.workspaces.Current()
	if err != nil {
		return Report{}, fmt.Errorf("current workspace: %w", err)
	}
	if current == nil {
		return Report{}, fmt.Errorf("workspace not open")
	}
	db := current.DB()
	now := s.now()
	var report Report
	if err := s.cards(db, now, &report); err != nil {
		return Report{}, err
	}
	reviewsByDay := map[string]int{}
	if err := reviews(db, now.Location(), &report, reviewsByDay); err != nil {
		return Report{}, err
	}
	if err := quizAnswers(db, &report); err != nil {
		return Report{}, err
	}
	studied := map[string]bool{}
	for day := range reviewsByDay {
		studied[day] = true
	}
	if err := finishedQuizzes(db, now.Location(), &report, studied); err != nil {
		return Report{}, err
	}
	report.StudyDays = len(studied)
	report.StreakDays = streak(studied, now)
	report.Activity = activity(reviewsByDay, now)
	return report, nil
}

func (s *Service) cards(db *sql.DB, now time.Time, report *Report) error {
	rows, err := db.Query(`
SELECT ri.payload_json
FROM flashcards f
INNER JOIN review_items ri ON ri.item_type = 'flashcard' AND json_extract(ri.payload_json, '$.flashcard_id') = f.id
WHERE f.note_id` + notTrashed)
	if err != nil {
		return fmt.Errorf("list cards: %w", err)
	}
	defer rows.Close()
	total := 0.0
	for rows.Next() {
		var raw string
		if err := rows.Scan(&raw); err != nil {
			return fmt.Errorf("scan card: %w", err)
		}
		report.Cards++
		payload, err := s.scheduler.ParsePayload(raw)
		if err != nil {
			continue
		}
		if p, ok := s.scheduler.Retrievability(payload.Card, now.UTC()); ok {
			total += p
			report.ReviewedCards++
		}
	}
	if err := rows.Err(); err != nil {
		return fmt.Errorf("iterate cards: %w", err)
	}
	report.MeanRetrievability = rate(total, report.ReviewedCards)
	return nil
}

func reviews(db *sql.DB, location *time.Location, report *Report, byDay map[string]int) error {
	rows, err := db.Query(`
SELECT rl.result, rl.reviewed_at
FROM review_logs rl
INNER JOIN review_items ri ON ri.id = rl.review_item_id
INNER JOIN flashcards f ON f.id = json_extract(ri.payload_json, '$.flashcard_id')
WHERE ri.item_type = 'flashcard' AND f.note_id` + notTrashed)
	if err != nil {
		return fmt.Errorf("list reviews: %w", err)
	}
	defer rows.Close()
	recalled := 0
	for rows.Next() {
		var result, reviewedAt string
		if err := rows.Scan(&result, &reviewedAt); err != nil {
			return fmt.Errorf("scan review: %w", err)
		}
		report.Reviews++
		if result != "again" {
			recalled++
		}
		if day, ok := localDay(reviewedAt, location); ok {
			byDay[day]++
		}
	}
	if err := rows.Err(); err != nil {
		return fmt.Errorf("iterate reviews: %w", err)
	}
	report.Retention = rate(float64(recalled), report.Reviews)
	return nil
}

func quizAnswers(db *sql.DB, report *Report) error {
	err := db.QueryRow(`
SELECT COUNT(*), COALESCE(SUM(qq.correct <> 0), 0)
FROM quiz_questions qq
INNER JOIN quiz_attempts qa ON qa.id = qq.attempt_id
WHERE COALESCE(qq.user_answer, '') <> '' AND qa.note_id`+notTrashed).Scan(&report.QuizAnswered, &report.QuizCorrect)
	if err != nil {
		return fmt.Errorf("count quiz answers: %w", err)
	}
	report.QuizAccuracy = rate(float64(report.QuizCorrect), report.QuizAnswered)
	return nil
}

func finishedQuizzes(db *sql.DB, location *time.Location, report *Report, studied map[string]bool) error {
	rows, err := db.Query(`
SELECT completed_at FROM quiz_attempts
WHERE COALESCE(completed_at, '') <> '' AND note_id` + notTrashed)
	if err != nil {
		return fmt.Errorf("list finished quizzes: %w", err)
	}
	defer rows.Close()
	for rows.Next() {
		var completedAt string
		if err := rows.Scan(&completedAt); err != nil {
			return fmt.Errorf("scan finished quiz: %w", err)
		}
		report.QuizzesDone++
		if day, ok := localDay(completedAt, location); ok {
			studied[day] = true
		}
	}
	if err := rows.Err(); err != nil {
		return fmt.Errorf("iterate finished quizzes: %w", err)
	}
	return nil
}

// dayBefore is the local date `days` before now. Noon keeps a clock change
// from landing on the wrong date.
func dayBefore(now time.Time, days int) string {
	return time.Date(now.Year(), now.Month(), now.Day()-days, 12, 0, 0, 0, now.Location()).Format(dayLayout)
}

func streak(studied map[string]bool, now time.Time) int {
	first := 0
	if !studied[dayBefore(now, 0)] {
		first = 1
	}
	count := 0
	for studied[dayBefore(now, first+count)] {
		count++
	}
	return count
}

func activity(byDay map[string]int, now time.Time) []Day {
	days := make([]Day, 0, activityDays)
	for i := activityDays - 1; i >= 0; i-- {
		date := dayBefore(now, i)
		days = append(days, Day{Date: date, Reviews: byDay[date]})
	}
	return days
}

func rate(part float64, total int) float64 {
	if total == 0 {
		return 0
	}
	return part / float64(total)
}

// localDay accepts the RFC 3339 stamps the app writes and SQLite's
// CURRENT_TIMESTAMP default from early rows, which is UTC.
func localDay(raw string, location *time.Location) (string, bool) {
	for _, layout := range []string{time.RFC3339Nano, "2006-01-02 15:04:05"} {
		if t, err := time.Parse(layout, raw); err == nil {
			return t.In(location).Format(dayLayout), true
		}
	}
	return "", false
}
