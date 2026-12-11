package quizzes

import (
	"encoding/json"
	"errors"
	"strings"
	"testing"

	"logbook/internal/notes"
	"logbook/internal/testing/dbtest"
)

type quizFixture struct {
	db      *dbtest.WorkspaceFixture
	service *Service
	noteID  int64
}

func newQuizFixture(t *testing.T) quizFixture {
	t.Helper()
	fixture := dbtest.NewWorkspace(t)
	provider := staticWorkspaceProvider{workspace: fixture.Workspace}
	note, err := notes.NewService(provider).Create("Cells", "Mitochondria make ATP.")
	if err != nil {
		t.Fatalf("Create() note error = %v", err)
	}
	return quizFixture{db: fixture, service: NewService(provider), noteID: note.ID}
}

func TestQuizIsEditedLikeFlashcards(t *testing.T) {
	f := newQuizFixture(t)
	quiz, err := f.service.CreateQuiz(f.noteID, "  Cell energy ")
	if err != nil {
		t.Fatalf("CreateQuiz() error = %v", err)
	}
	if quiz.Title != "Cell energy" || quiz.Kind != KindGeneral || quiz.NoteID != f.noteID {
		t.Fatalf("quiz = %+v", quiz)
	}
	first, err := f.service.AddItem(quiz.ID, mc("Which organelle makes ATP?", 1, "Nucleus", "Mitochondria"))
	if err != nil {
		t.Fatalf("AddItem() error = %v", err)
	}
	second, err := f.service.AddItem(quiz.ID, ItemInput{Type: ItemTyped, Prompt: "What does ATP store?", Answer: "Energy"})
	if err != nil {
		t.Fatalf("AddItem() error = %v", err)
	}
	if _, err := f.service.AddItem(quiz.ID, mc("Broken", 0, "only one")); !errors.Is(err, ErrAlternativeCount) {
		t.Fatalf("AddItem() invalid error = %v", err)
	}
	updated, err := f.service.UpdateItem(second.ID, ItemInput{Type: ItemTyped, Prompt: "What does ATP carry?", Answer: "Chemical energy", Explanation: "It is the energy currency."})
	if err != nil {
		t.Fatalf("UpdateItem() error = %v", err)
	}
	if updated.Prompt != "What does ATP carry?" || updated.Explanation == "" || updated.SortOrder != second.SortOrder {
		t.Fatalf("updated = %+v", updated)
	}
	if err := f.service.ReorderItems(quiz.ID, []int64{second.ID, first.ID}); err != nil {
		t.Fatalf("ReorderItems() error = %v", err)
	}
	if err := f.service.ReorderItems(quiz.ID, []int64{second.ID}); err == nil {
		t.Fatal("ReorderItems() with a missing item succeeded")
	}
	renamed, err := f.service.RenameQuiz(quiz.ID, "ATP")
	if err != nil {
		t.Fatalf("RenameQuiz() error = %v", err)
	}
	if _, err := f.service.RenameQuiz(quiz.ID, " "); err == nil {
		t.Fatal("RenameQuiz() accepted an empty title")
	}
	got, err := f.service.GetQuiz(quiz.ID)
	if err != nil {
		t.Fatalf("GetQuiz() error = %v", err)
	}
	if renamed.Title != "ATP" || got.Title != "ATP" || len(got.Items) != 2 || got.Items[0].ID != second.ID || got.Items[1].Answer != "Mitochondria" {
		t.Fatalf("quiz = %+v", got)
	}
	if err := f.service.DeleteItem(first.ID); err != nil {
		t.Fatalf("DeleteItem() error = %v", err)
	}
	list, err := f.service.ListQuizzes(f.noteID)
	if err != nil {
		t.Fatalf("ListQuizzes() error = %v", err)
	}
	if len(list) != 1 || list[0].ItemCount != 1 || list[0].TypedCount != 1 || list[0].MultipleChoiceCount != 0 {
		t.Fatalf("list = %+v", list)
	}
	if err := f.service.DeleteQuiz(quiz.ID); err != nil {
		t.Fatalf("DeleteQuiz() error = %v", err)
	}
	if list, _ := f.service.ListQuizzes(f.noteID); len(list) != 0 {
		t.Fatalf("list after delete = %+v", list)
	}
}

func TestGeneratedDraftIsPreviewedWithoutAnswersAndSavedOnlyOnConfirm(t *testing.T) {
	f := newQuizFixture(t)
	items := []ItemInput{
		mc("Which organelle makes ATP?", 1, "Nucleus", "Mitochondria", "Ribosome"),
		{Type: ItemTyped, Prompt: "What does ATP store?", Answer: "Energy", Explanation: "secret explanation"},
	}
	preview, err := f.service.CreateDraftOn(f.db.DB(), f.noteID, "Cells quiz", KindGeneral, items)
	if err != nil {
		t.Fatalf("CreateDraftOn() error = %v", err)
	}
	if len(preview.Items) != 2 || preview.Items[0].Type != ItemMultipleChoice || len(preview.Items[0].Alternatives) != 3 || preview.Items[1].Type != ItemTyped {
		t.Fatalf("preview = %+v", preview)
	}
	encoded, _ := json.Marshal(preview)
	for _, secret := range []string{"Energy", "secret explanation", "correct", "answer"} {
		if strings.Contains(string(encoded), secret) {
			t.Fatalf("preview %s leaks %q", encoded, secret)
		}
	}
	if list, _ := f.service.ListQuizzes(f.noteID); len(list) != 0 {
		t.Fatalf("draft is listed before confirmation: %+v", list)
	}
	if _, err := f.service.GetQuiz(preview.QuizID); !errors.Is(err, ErrQuizNotFound) {
		t.Fatalf("GetQuiz(draft) error = %v, want ErrQuizNotFound", err)
	}
	if _, err := f.service.StartAttempt(preview.QuizID); !errors.Is(err, ErrQuizNotFound) {
		t.Fatalf("StartAttempt(draft) error = %v, want ErrQuizNotFound", err)
	}
	again, err := f.service.DraftPreview(preview.QuizID)
	if err != nil || len(again.Items) != 2 {
		t.Fatalf("DraftPreview() = %+v, %v", again, err)
	}
	saved, err := f.service.ConfirmDraft(preview.QuizID)
	if err != nil {
		t.Fatalf("ConfirmDraft() error = %v", err)
	}
	if saved.ID != preview.QuizID || saved.ItemCount != 2 {
		t.Fatalf("saved = %+v", saved)
	}
	if _, err := f.service.ConfirmDraft(preview.QuizID); err != nil {
		t.Fatalf("second ConfirmDraft() error = %v, want the saved quiz again", err)
	}
	if list, _ := f.service.ListQuizzes(f.noteID); len(list) != 1 {
		t.Fatalf("list after confirm = %+v", list)
	}
	if err := f.service.DismissDraft(preview.QuizID); err != nil {
		t.Fatalf("DismissDraft(saved) error = %v", err)
	}
	if list, _ := f.service.ListQuizzes(f.noteID); len(list) != 1 {
		t.Fatal("dismissing a saved quiz deleted it")
	}
}

func TestDismissDeletesTheDraft(t *testing.T) {
	f := newQuizFixture(t)
	preview, err := f.service.CreateDraftOn(f.db.DB(), f.noteID, "Draft", KindGeneral, []ItemInput{{Type: ItemTyped, Prompt: "What makes ATP?", Answer: "Mitochondria"}})
	if err != nil {
		t.Fatalf("CreateDraftOn() error = %v", err)
	}
	if err := f.service.DismissDraft(preview.QuizID); err != nil {
		t.Fatalf("DismissDraft() error = %v", err)
	}
	if err := f.service.DismissDraft(preview.QuizID); err != nil {
		t.Fatalf("second DismissDraft() error = %v, want nil", err)
	}
	var count int
	if err := f.db.DB().QueryRow(`SELECT COUNT(*) FROM quizzes`).Scan(&count); err != nil || count != 0 {
		t.Fatalf("quizzes = %d (%v), want the draft deleted", count, err)
	}
	if _, err := f.service.ConfirmDraft(preview.QuizID); !errors.Is(err, ErrQuizNotFound) {
		t.Fatalf("ConfirmDraft(dismissed) error = %v", err)
	}
	if _, err := f.service.CreateDraftOn(f.db.DB(), f.noteID, "Empty", KindGeneral, nil); err == nil {
		t.Fatal("CreateDraftOn() with no items succeeded")
	}
}

func TestAttemptChecksChoicesAndTypedAnswersAndKeepsTheScore(t *testing.T) {
	f := newQuizFixture(t)
	quiz, err := f.service.CreateQuiz(f.noteID, "ATP")
	if err != nil {
		t.Fatal(err)
	}
	if _, err := f.service.StartAttempt(quiz.ID); err == nil {
		t.Fatal("StartAttempt() on an empty quiz succeeded")
	}
	if _, err := f.service.AddItem(quiz.ID, mc("Which organelle makes ATP?", 1, "Nucleus", "Mitochondria")); err != nil {
		t.Fatal(err)
	}
	if _, err := f.service.AddItem(quiz.ID, ItemInput{Type: ItemTyped, Prompt: "What does ATP store?", Answer: "Chemical energy"}); err != nil {
		t.Fatal(err)
	}
	view, err := f.service.StartAttempt(quiz.ID)
	if err != nil {
		t.Fatalf("StartAttempt() error = %v", err)
	}
	encoded, _ := json.Marshal(view)
	if strings.Contains(string(encoded), "Chemical energy") || strings.Contains(string(encoded), "correct") {
		t.Fatalf("attempt view leaks answers: %s", encoded)
	}
	if view.Attempt.QuizID != quiz.ID || len(view.Questions) != 2 || view.Questions[0].Alternatives[1] != "Mitochondria" {
		t.Fatalf("view = %+v", view)
	}
	choice := view.Questions[0]
	typed := view.Questions[1]
	if _, err := f.service.SubmitAnswer(view.Attempt.ID, choice.ID, "Mitochondria"); !errors.Is(err, ErrWrongQuestionType) {
		t.Fatalf("SubmitAnswer(multiple choice) error = %v", err)
	}
	if _, err := f.service.SubmitChoice(view.Attempt.ID, choice.ID, 7); err == nil {
		t.Fatal("SubmitChoice() out of range succeeded")
	}
	answered, err := f.service.SubmitChoice(view.Attempt.ID, choice.ID, 1)
	if err != nil {
		t.Fatalf("SubmitChoice() error = %v", err)
	}
	if !answered.Correct || answered.ChosenIndex != 1 || answered.UserAnswer != "Mitochondria" || answered.Answer != "Mitochondria" {
		t.Fatalf("answered = %+v", answered)
	}
	if _, err := f.service.SubmitChoice(view.Attempt.ID, typed.ID, 0); !errors.Is(err, ErrWrongQuestionType) {
		t.Fatalf("SubmitChoice(typed) error = %v", err)
	}
	typedResult, err := f.service.SubmitAnswer(view.Attempt.ID, typed.ID, "  chemical   ENERGY ")
	if err != nil || !typedResult.Correct {
		t.Fatalf("SubmitAnswer() = %+v, %v", typedResult, err)
	}
	// Editing the quiz afterwards never changes the attempt.
	quizNow, _ := f.service.GetQuiz(quiz.ID)
	if _, err := f.service.UpdateItem(quizNow.Items[1].ID, ItemInput{Type: ItemTyped, Prompt: "Changed", Answer: "Changed"}); err != nil {
		t.Fatal(err)
	}
	completed, err := f.service.Complete(view.Attempt.ID)
	if err != nil {
		t.Fatalf("Complete() error = %v", err)
	}
	if completed.Score != 2 || completed.Total != 2 || completed.QuizID != quiz.ID || completed.Questions[1].Prompt != "What does ATP store?" {
		t.Fatalf("completed = %+v", completed)
	}
	attempts, err := f.service.ListQuizAttempts(quiz.ID)
	if err != nil || len(attempts) != 1 || attempts[0].Score != 2 {
		t.Fatalf("ListQuizAttempts() = %+v, %v", attempts, err)
	}
	byNote, err := f.service.ListAttempts(f.noteID)
	if err != nil || len(byNote) != 1 || byNote[0].QuizID != quiz.ID {
		t.Fatalf("ListAttempts() = %+v, %v", byNote, err)
	}
	full, err := f.service.GetAttempt(view.Attempt.ID)
	if err != nil || len(full.Questions) != 2 || full.Questions[0].Alternatives[1].Correct != true {
		t.Fatalf("GetAttempt() = %+v, %v", full, err)
	}
	list, _ := f.service.ListQuizzes(f.noteID)
	if list[0].AttemptCount != 1 || list[0].LastScore != 2 || list[0].LastTotal != 2 {
		t.Fatalf("summary = %+v", list[0])
	}
	if err := f.service.DeleteQuiz(quiz.ID); err != nil {
		t.Fatal(err)
	}
	if attempts, _ := f.service.ListAttempts(f.noteID); len(attempts) != 0 {
		t.Fatalf("attempts after deleting the quiz = %+v", attempts)
	}
}

func TestLegacyStartSavesTheQuizItRuns(t *testing.T) {
	f := newQuizFixture(t)
	started, err := f.service.StartFromBody(f.noteID, "Cells store extra energy for later use.")
	if err != nil {
		t.Fatalf("StartFromBody() error = %v", err)
	}
	list, err := f.service.ListQuizzes(f.noteID)
	if err != nil || len(list) != 1 || list[0].ID != started.Attempt.QuizID || list[0].Kind != KindGeneral {
		t.Fatalf("ListQuizzes() = %+v, %v; want the started quiz saved", list, err)
	}
	enem, err := f.service.StartFromQuestionsThenOn(f.db.DB(), f.noteID, []QuestionDraft{{Prompt: "Qual?", Answer: "Esta", Area: "natureza"}}, nil)
	if err != nil {
		t.Fatalf("StartFromQuestionsThenOn() error = %v", err)
	}
	quiz, err := f.service.GetQuiz(enem.Attempt.QuizID)
	if err != nil || quiz.Kind != KindENEM || quiz.Items[0].Area != "natureza" {
		t.Fatalf("ENEM quiz = %+v, %v", quiz, err)
	}
}

func TestKeepAndDismissIndividualDraftItems(t *testing.T) {
	f := newQuizFixture(t)
	draft, err := f.service.CreateDraftOn(f.db.DB(), f.noteID, "ENEM: Bio", KindENEM, []ItemInput{
		{Type: ItemTyped, Prompt: "Question 1", Answer: "A1", Area: "natureza", Origin: OriginENEM},
		{Type: ItemTyped, Prompt: "Question 2", Answer: "A2", Area: "natureza", Origin: OriginGenerated},
		{Type: ItemTyped, Prompt: "Question 3", Answer: "A3", Area: "natureza", Origin: OriginGenerated},
	})
	if err != nil {
		t.Fatalf("CreateDraftOn() error = %v", err)
	}
	if len(draft.Items) != 3 || draft.Items[0].ID == 0 || draft.Items[1].ID == 0 || draft.Items[2].ID == 0 {
		t.Fatalf("preview items missing IDs: %+v", draft.Items)
	}

	// Dismissing one item removes it from the draft and keeps the other two.
	if err := f.service.DismissDraftItem(draft.QuizID, draft.Items[1].ID); err != nil {
		t.Fatalf("DismissDraftItem() error = %v", err)
	}
	preview, err := f.service.DraftPreview(draft.QuizID)
	if err != nil || len(preview.Items) != 2 {
		t.Fatalf("DraftPreview() after dismiss = %+v, %v", preview, err)
	}

	// Keeping the first item creates a saved quiz with that item.
	saved, err := f.service.KeepDraftItem(draft.QuizID, draft.Items[0].ID, 0)
	if err != nil {
		t.Fatalf("KeepDraftItem(first) error = %v", err)
	}
	if saved.ItemCount != 1 || saved.Kind != KindENEM || saved.Title != "ENEM: Bio" {
		t.Fatalf("saved after first keep = %+v", saved)
	}

	// Keeping the last remaining item appends to the same saved quiz and deletes the empty draft.
	saved, err = f.service.KeepDraftItem(draft.QuizID, draft.Items[2].ID, saved.ID)
	if err != nil {
		t.Fatalf("KeepDraftItem(last) error = %v", err)
	}
	if saved.ItemCount != 2 {
		t.Fatalf("saved after second keep = %+v, want 2 items", saved)
	}
	if _, err := f.service.DraftPreview(draft.QuizID); !errors.Is(err, ErrQuizNotFound) {
		t.Fatalf("DraftPreview() after draining draft = %v, want ErrQuizNotFound", err)
	}
	quiz, err := f.service.GetQuiz(saved.ID)
	if err != nil || len(quiz.Items) != 2 || quiz.Items[0].Prompt != "Question 1" || quiz.Items[1].Prompt != "Question 3" {
		t.Fatalf("saved quiz items = %+v, %v", quiz.Items, err)
	}
}
