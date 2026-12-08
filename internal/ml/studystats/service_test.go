package studystats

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

func TestReportGroupsRealUseByENEMArea(t *testing.T) {
	fixture := dbtest.NewWorkspace(t)
	provider := staticWorkspace{fixture.Workspace}
	reviewService := review.NewService(provider)
	cards := flashcards.NewService(provider, reviewService)
	quizService := quizzes.NewService(provider)
	note, err := notes.NewService(provider).Create("ENEM", "Body")
	if err != nil {
		t.Fatalf("Create() note error = %v", err)
	}

	created, err := cards.CreateMany(note.ID, []flashcards.CardDraft{
		{Front: "O2?", Back: "Fotossíntese", ENEMArea: "natureza", ENEMBaseQuestionID: "2023-100"},
		{Front: "Cloroplasto?", Back: "Organela", ENEMArea: "natureza", ENEMBaseQuestionID: "2023-100"},
		{Front: "Plain card", Back: "No area"},
	})
	if err != nil {
		t.Fatalf("CreateMany() error = %v", err)
	}
	for _, rating := range []string{"good", "again", "good"} {
		if _, err := reviewService.Rate(created[0].ReviewItemID, rating); err != nil {
			t.Fatalf("Rate() error = %v", err)
		}
	}
	if _, err := reviewService.Rate(created[2].ReviewItemID, "again"); err != nil {
		t.Fatalf("Rate() plain card error = %v", err)
	}

	quiz, err := quizService.StartFromQuestionsThenOn(fixture.DB(), note.ID, []quizzes.QuestionDraft{
		{Prompt: "O2?", Answer: "Fotossíntese", Area: "natureza"},
		{Prompt: "Pi?", Answer: "3,14", Area: "matematica"},
		{Prompt: "Unanswered", Answer: "x", Area: "matematica"},
	}, nil)
	if err != nil {
		t.Fatalf("StartFromQuestionsThenOn() error = %v", err)
	}
	if _, err := quizService.SubmitAnswer(quiz.Attempt.ID, quiz.Questions[0].ID, "fotossíntese"); err != nil {
		t.Fatalf("SubmitAnswer() error = %v", err)
	}
	if _, err := quizService.SubmitAnswer(quiz.Attempt.ID, quiz.Questions[1].ID, "wrong"); err != nil {
		t.Fatalf("SubmitAnswer() error = %v", err)
	}

	service := NewService(provider)
	service.now = func() time.Time { return time.Now().UTC().Add(3 * 24 * time.Hour) }
	report, err := service.Report()
	if err != nil {
		t.Fatalf("Report() error = %v", err)
	}
	if !report.Real || !report.FSRS.Real {
		t.Fatal("report must be marked as real data")
	}
	if len(report.Areas) != 2 || report.Areas[0].Area != "natureza" || report.Areas[1].Area != "matematica" {
		t.Fatalf("areas = %+v, want natureza then matematica (exam order), no untagged area", report.Areas)
	}

	natureza := report.Areas[0]
	if natureza.Cards != 2 || natureza.Reviews != 3 || math.Abs(natureza.Retention-2.0/3.0) > 1e-9 {
		t.Fatalf("natureza = %+v, want 2 cards, 3 reviews, retention 2/3", natureza)
	}
	if natureza.MeanRetrievability <= 0 || natureza.MeanRetrievability >= 1 {
		t.Fatalf("natureza mean retrievability = %v, want a probability from the reviewed card only", natureza.MeanRetrievability)
	}
	if natureza.QuizAnswered != 1 || natureza.QuizCorrect != 1 || natureza.QuizAccuracy != 1 {
		t.Fatalf("natureza quiz = %+v, want 1/1", natureza)
	}

	matematica := report.Areas[1]
	if matematica.Cards != 0 || matematica.Reviews != 0 || matematica.QuizAnswered != 1 || matematica.QuizCorrect != 0 || matematica.QuizAccuracy != 0 {
		t.Fatalf("matematica = %+v, want only one wrong quiz answer; unanswered questions do not count", matematica)
	}

	// Four reviews across two cards: the ENEM card's second and third reviews
	// are scored; the plain card contributes to the log but has no repeat.
	if report.FSRS.Reviews != 2 {
		t.Fatalf("FSRS.Reviews = %d, want 2", report.FSRS.Reviews)
	}
	if report.FSRS.LogLoss <= 0 || math.IsInf(report.FSRS.LogLoss, 0) || report.FSRS.ConstantLogLoss <= 0 {
		t.Fatalf("FSRS evaluation = %+v, want finite positive losses", report.FSRS)
	}
}

func TestReportIsEmptyWithoutENEMStudyData(t *testing.T) {
	fixture := dbtest.NewWorkspace(t)
	report, err := NewService(staticWorkspace{fixture.Workspace}).Report()
	if err != nil {
		t.Fatalf("Report() error = %v", err)
	}
	if len(report.Areas) != 0 || report.FSRS.Reviews != 0 || !report.Real {
		t.Fatalf("report = %+v, want empty real report", report)
	}
}

// A trashed note leaves every figure of the report together: its cards, its
// reviews, its quiz answers and its FSRS log. Restoring the note brings them back.
func TestReportLeavesOutTrashedNotesAndCountsThemAgainOnRestore(t *testing.T) {
	fixture := dbtest.NewWorkspace(t)
	provider := staticWorkspace{fixture.Workspace}
	reviewService := review.NewService(provider)
	cards := flashcards.NewService(provider, reviewService)
	quizService := quizzes.NewService(provider)
	noteService := notes.NewService(provider)
	note, err := noteService.Create("ENEM", "Body")
	if err != nil {
		t.Fatalf("Create() note error = %v", err)
	}

	created, err := cards.CreateMany(note.ID, []flashcards.CardDraft{
		{Front: "O2?", Back: "Fotossíntese", ENEMArea: "natureza", ENEMBaseQuestionID: "2023-100"},
	})
	if err != nil {
		t.Fatalf("CreateMany() error = %v", err)
	}
	for _, rating := range []string{"good", "again", "good"} {
		if _, err := reviewService.Rate(created[0].ReviewItemID, rating); err != nil {
			t.Fatalf("Rate() error = %v", err)
		}
	}
	quiz, err := quizService.StartFromQuestionsThenOn(fixture.DB(), note.ID, []quizzes.QuestionDraft{
		{Prompt: "O2?", Answer: "Fotossíntese", Area: "natureza"},
	}, nil)
	if err != nil {
		t.Fatalf("StartFromQuestionsThenOn() error = %v", err)
	}
	if _, err := quizService.SubmitAnswer(quiz.Attempt.ID, quiz.Questions[0].ID, "fotossíntese"); err != nil {
		t.Fatalf("SubmitAnswer() error = %v", err)
	}

	service := NewService(provider)
	report, err := service.Report()
	if err != nil {
		t.Fatalf("Report() error = %v", err)
	}
	if len(report.Areas) != 1 || report.Areas[0].QuizAnswered != 1 || report.Areas[0].Cards != 1 || report.FSRS.Reviews != 2 {
		t.Fatalf("report before trashing = %+v, want 1 card, 1 quiz answer, 2 scored FSRS reviews", report)
	}

	item, err := noteService.TrashNote(note.ID, time.Now().UTC())
	if err != nil {
		t.Fatalf("TrashNote() error = %v", err)
	}
	report, err = service.Report()
	if err != nil {
		t.Fatalf("Report() after trashing error = %v", err)
	}
	if len(report.Areas) != 0 || report.FSRS.Reviews != 0 {
		t.Fatalf("report with the note in the trash = %+v, want no areas and no FSRS reviews", report)
	}

	if _, err := noteService.RestoreNote(item.ID); err != nil {
		t.Fatalf("RestoreNote() error = %v", err)
	}
	report, err = service.Report()
	if err != nil {
		t.Fatalf("Report() after restoring error = %v", err)
	}
	if len(report.Areas) != 1 || report.Areas[0].QuizAnswered != 1 || report.Areas[0].Cards != 1 || report.FSRS.Reviews != 2 {
		t.Fatalf("report after restoring = %+v, want the card, quiz answer and FSRS review back", report)
	}
}
