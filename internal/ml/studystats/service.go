// Package studystats reports the learner-performance indicators of the ML
// track (RF12 in Logbook-ML docs/specs/ml-track.md) over the student's real use:
// retention, mean FSRS retrievability, and ENEM quiz accuracy per ENEM area,
// plus the FSRS log loss against a constant prediction.
package studystats

import (
	"database/sql"
	"fmt"
	"sort"
	"time"

	"logbook/internal/ml/enem"
	"logbook/internal/review"
	"logbook/internal/workspace"
)

// AreaIndicator describes one ENEM area over real use. Rates are 0..1.
type AreaIndicator struct {
	Area               string  `json:"area"`
	Cards              int     `json:"cards"`
	Reviews            int     `json:"reviews"`
	Retention          float64 `json:"retention"`          // share of reviews recalled (rating != again)
	MeanRetrievability float64 `json:"meanRetrievability"` // mean FSRS recall probability now, over reviewed cards
	QuizAnswered       int     `json:"quizAnswered"`
	QuizCorrect        int     `json:"quizCorrect"`
	QuizAccuracy       float64 `json:"quizAccuracy"`
}

// Report is what the study view shows.
type Report struct {
	Areas []AreaIndicator `json:"areas"`
	FSRS  FSRSEvaluation  `json:"fsrs"`
	// Real marks every number as computed from the student's own reviews and
	// quiz answers.
	Real bool `json:"real"`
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

// Report computes the indicators for every ENEM area with study data.
func (s *Service) Report() (Report, error) {
	current, err := s.workspaces.Current()
	if err != nil {
		return Report{}, fmt.Errorf("current workspace: %w", err)
	}
	if current == nil {
		return Report{}, fmt.Errorf("workspace not open")
	}
	db := current.DB()
	areas := map[string]*AreaIndicator{}
	area := func(name string) *AreaIndicator {
		if _, ok := areas[name]; !ok {
			areas[name] = &AreaIndicator{Area: name}
		}
		return areas[name]
	}

	if err := s.cardIndicators(db, area); err != nil {
		return Report{}, err
	}
	if err := reviewIndicators(db, area); err != nil {
		return Report{}, err
	}
	if err := quizIndicators(db, area); err != nil {
		return Report{}, err
	}
	entries, err := loadLog(db)
	if err != nil {
		return Report{}, err
	}

	report := Report{Areas: make([]AreaIndicator, 0, len(areas)), FSRS: replay(s.scheduler, entries), Real: true}
	for _, indicator := range areas {
		report.Areas = append(report.Areas, *indicator)
	}
	sort.Slice(report.Areas, func(i, j int) bool { return areaRank(report.Areas[i].Area) < areaRank(report.Areas[j].Area) })
	return report, nil
}

func (s *Service) cardIndicators(db *sql.DB, area func(string) *AreaIndicator) error {
	rows, err := db.Query(`
SELECT f.enem_area, ri.payload_json
FROM flashcards f
INNER JOIN review_items ri ON ri.item_type = 'flashcard' AND json_extract(ri.payload_json, '$.flashcard_id') = f.id
WHERE f.enem_area <> ''
  AND f.note_id NOT IN (SELECT id FROM notes WHERE trash_item_id IS NOT NULL)`)
	if err != nil {
		return fmt.Errorf("list enem cards: %w", err)
	}
	defer rows.Close()
	now := s.now().UTC()
	sums := map[string]struct {
		total float64
		n     int
	}{}
	for rows.Next() {
		var name, raw string
		if err := rows.Scan(&name, &raw); err != nil {
			return fmt.Errorf("scan enem card: %w", err)
		}
		indicator := area(name)
		indicator.Cards++
		payload, err := s.scheduler.ParsePayload(raw)
		if err != nil {
			continue
		}
		if p, ok := s.scheduler.Retrievability(payload.Card, now); ok {
			sum := sums[name]
			sum.total += p
			sum.n++
			sums[name] = sum
		}
	}
	if err := rows.Err(); err != nil {
		return fmt.Errorf("iterate enem cards: %w", err)
	}
	for name, sum := range sums {
		if sum.n > 0 {
			area(name).MeanRetrievability = sum.total / float64(sum.n)
		}
	}
	return nil
}

func reviewIndicators(db *sql.DB, area func(string) *AreaIndicator) error {
	rows, err := db.Query(`
SELECT f.enem_area, rl.result
FROM review_logs rl
INNER JOIN review_items ri ON ri.id = rl.review_item_id
INNER JOIN flashcards f ON f.id = json_extract(ri.payload_json, '$.flashcard_id')
WHERE f.enem_area <> ''
  AND f.note_id NOT IN (SELECT id FROM notes WHERE trash_item_id IS NOT NULL)`)
	if err != nil {
		return fmt.Errorf("list enem reviews: %w", err)
	}
	defer rows.Close()
	recalled := map[string]int{}
	for rows.Next() {
		var name, result string
		if err := rows.Scan(&name, &result); err != nil {
			return fmt.Errorf("scan enem review: %w", err)
		}
		indicator := area(name)
		indicator.Reviews++
		if result != "again" {
			recalled[name]++
		}
	}
	if err := rows.Err(); err != nil {
		return fmt.Errorf("iterate enem reviews: %w", err)
	}
	for name, count := range recalled {
		if indicator := area(name); indicator.Reviews > 0 {
			indicator.Retention = float64(count) / float64(indicator.Reviews)
		}
	}
	return nil
}

func quizIndicators(db *sql.DB, area func(string) *AreaIndicator) error {
	rows, err := db.Query(`
SELECT qq.enem_area, qq.correct
FROM quiz_questions qq
INNER JOIN quiz_attempts qa ON qa.id = qq.attempt_id
WHERE qq.enem_area <> '' AND COALESCE(qq.user_answer, '') <> ''
  AND qa.note_id NOT IN (SELECT id FROM notes WHERE trash_item_id IS NOT NULL)`)
	if err != nil {
		return fmt.Errorf("list enem quiz answers: %w", err)
	}
	defer rows.Close()
	answered := map[string]bool{}
	for rows.Next() {
		var name string
		var correct int
		if err := rows.Scan(&name, &correct); err != nil {
			return fmt.Errorf("scan enem quiz answer: %w", err)
		}
		indicator := area(name)
		indicator.QuizAnswered++
		if correct != 0 {
			indicator.QuizCorrect++
		}
		answered[name] = true
	}
	if err := rows.Err(); err != nil {
		return fmt.Errorf("iterate enem quiz answers: %w", err)
	}
	for name := range answered {
		indicator := area(name)
		indicator.QuizAccuracy = float64(indicator.QuizCorrect) / float64(indicator.QuizAnswered)
	}
	return nil
}

// loadLog reads every flashcard review in the workspace, ENEM or not: the FSRS
// evaluation is about the scheduler, so it uses all real reviews, except those
// of cards whose note is in the trash.
func loadLog(db *sql.DB) ([]logEntry, error) {
	rows, err := db.Query(`
SELECT rl.review_item_id, ri.created_at, rl.reviewed_at, rl.result
FROM review_logs rl
INNER JOIN review_items ri ON ri.id = rl.review_item_id
WHERE ri.item_type = 'flashcard'
  AND NOT EXISTS (
    SELECT 1 FROM flashcards f
    INNER JOIN notes n ON n.id = f.note_id
    WHERE f.id = json_extract(ri.payload_json, '$.flashcard_id') AND n.trash_item_id IS NOT NULL)
ORDER BY rl.reviewed_at ASC, rl.id ASC`)
	if err != nil {
		return nil, fmt.Errorf("list review log: %w", err)
	}
	defer rows.Close()
	entries := make([]logEntry, 0)
	for rows.Next() {
		var entry logEntry
		var createdAt, reviewedAt string
		if err := rows.Scan(&entry.ReviewItemID, &createdAt, &reviewedAt, &entry.Rating); err != nil {
			return nil, fmt.Errorf("scan review log: %w", err)
		}
		entry.CreatedAt = parseTime(createdAt)
		entry.ReviewedAt = parseTime(reviewedAt)
		entries = append(entries, entry)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("iterate review log: %w", err)
	}
	return entries, nil
}

// parseTime accepts the RFC 3339 stamps the app writes and SQLite's
// CURRENT_TIMESTAMP default from early rows.
func parseTime(raw string) time.Time {
	for _, layout := range []string{time.RFC3339Nano, time.RFC3339, "2006-01-02 15:04:05"} {
		if t, err := time.Parse(layout, raw); err == nil {
			return t.UTC()
		}
	}
	return time.Time{}
}

func areaRank(name string) int {
	for i, area := range enem.Areas {
		if string(area) == name {
			return i
		}
	}
	return len(enem.Areas)
}
