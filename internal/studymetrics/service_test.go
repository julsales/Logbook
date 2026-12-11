package studymetrics

import (
	"math"
	"testing"
	"time"

	"logbook/internal/flashcards"
	"logbook/internal/notes"
	"logbook/internal/quizzes"
	"logbook/internal/review"
	"logbook/internal/testing/dbtest"
	"logbook/internal/workspace"
)

type staticWorkspace struct{ ws *workspace.Workspace }

func (p staticWorkspace) Current() (*workspace.Workspace, error) { return p.ws, nil }

func TestReportCoversEveryCardAndQuizOutsideTheTrash(t *testing.T) {
	fixture := dbtest.NewWorkspace(t)
	provider := staticWorkspace{fixture.Workspace}
	reviewService := review.NewService(provider)
	cards := flashcards.NewService(provider, reviewService)
	quizService := quizzes.NewService(provider)
	noteService := notes.NewService(provider)
	study := func(title string) int64 {
		note, err := noteService.Create(title, "Body")
		if err != nil {
			t.Fatalf("Create() error = %v", err)
		}
		created, err := cards.CreateMany(note.ID, []flashcards.CardDraft{{Front: "a", Back: "b"}, {Front: "c", Back: "d"}})
		if err != nil {
			t.Fatalf("CreateMany() error = %v", err)
		}
		for _, rating := range []string{"good", "again", "good"} {
			if _, err := reviewService.Rate(created[0].ReviewItemID, rating); err != nil {
				t.Fatalf("Rate() error = %v", err)
			}
		}
		quiz, err := quizService.StartFromQuestionsThenOn(fixture.DB(), note.ID, []quizzes.QuestionDraft{
			{Prompt: "O2?", Answer: "Fotossíntese"}, {Prompt: "Pi?", Answer: "3,14"}, {Prompt: "Unanswered", Answer: "x"},
		}, nil)
		if err != nil {
			t.Fatalf("start quiz error = %v", err)
		}
		for i, answer := range []string{"fotossíntese", "wrong"} {
			if _, err := quizService.SubmitAnswer(quiz.Attempt.ID, quiz.Questions[i].ID, answer); err != nil {
				t.Fatalf("SubmitAnswer() error = %v", err)
			}
		}
		return note.ID
	}
	study("Kept")
	trashed := study("Trashed")
	if _, err := fixture.DB().Exec(`UPDATE notes SET trash_item_id = 1 WHERE id = ?`, trashed); err != nil {
		t.Fatalf("trash note: %v", err)
	}

	report, err := NewService(provider).Report()
	if err != nil {
		t.Fatalf("Report() error = %v", err)
	}
	if report.Cards != 2 || report.ReviewedCards != 1 || report.Reviews != 3 || math.Abs(report.Retention-2.0/3) > 1e-9 {
		t.Fatalf("reviews = %+v, want 2 cards, 1 reviewed, 3 reviews, retention 2/3", report)
	}
	if report.QuizAnswered != 2 || report.QuizCorrect != 1 || report.QuizAccuracy != 0.5 || report.QuizzesDone != 0 {
		t.Fatalf("quizzes = %+v, want 1 of 2 correct and none finished", report)
	}
	if report.StudyDays != 1 || report.StreakDays != 1 {
		t.Fatalf("days = %+v, want one study day", report)
	}
	if len(report.Activity) != activityDays || report.Activity[activityDays-1].Reviews != 3 {
		t.Fatalf("activity = %+v, want today's 3 reviews last", report.Activity)
	}
}

func TestReportOfAnEmptyWorkspaceIsZero(t *testing.T) {
	fixture := dbtest.NewWorkspace(t)
	report, err := NewService(staticWorkspace{fixture.Workspace}).Report()
	if err != nil {
		t.Fatalf("Report() error = %v", err)
	}
	if report.Cards != 0 || report.Retention != 0 || report.StreakDays != 0 || len(report.Activity) != activityDays {
		t.Fatalf("report = %+v, want zeros and an empty activity", report)
	}
}

func TestStreakEndsTodayOrYesterday(t *testing.T) {
	now := time.Date(2026, 12, 10, 9, 0, 0, 0, time.UTC)
	for name, tc := range map[string]struct {
		days []string
		want int
	}{
		"today":           {[]string{"2026-12-10", "2026-12-09", "2026-12-07"}, 2},
		"up to yesterday": {[]string{"2026-12-09", "2026-12-08"}, 2},
		"broken":          {[]string{"2026-12-08"}, 0},
	} {
		studied := map[string]bool{}
		for _, day := range tc.days {
			studied[day] = true
		}
		if got := streak(studied, now); got != tc.want {
			t.Errorf("%s: streak = %d, want %d", name, got, tc.want)
		}
	}
}

func TestLocalDayFollowsTheStudentsClock(t *testing.T) {
	brasilia := time.FixedZone("BRT", -3*60*60)
	for _, raw := range []string{"2026-12-10T01:30:00Z", "2026-12-10 01:30:00"} {
		if day, ok := localDay(raw, brasilia); !ok || day != "2026-12-09" {
			t.Errorf("localDay(%q) = %q, %v, want 2026-12-09", raw, day, ok)
		}
	}
}
