package quizzes

import "testing"

func TestADraftDropsQuestionsRepeatedWordForWord(t *testing.T) {
	f := newQuizFixture(t)
	items := []ItemInput{
		mc("Which organelle makes ATP?", 1, "Nucleus", "Mitochondria", "Ribosome"),
		mc("  which organelle MAKES atp ", 0, "Mitochondria", "Nucleus", "Ribosome"),
		mc("Which organelle makes ATP", 2, "Nucleus", "Ribosome", "Mitochondria"),
		mc("Where is DNA kept?", 0, "Nucleus", "Mitochondria", "Ribosome"),
	}
	preview, err := f.service.CreateDraftOn(f.db.DB(), f.noteID, "Cells quiz", KindGeneral, items)
	if err != nil {
		t.Fatalf("CreateDraftOn() error = %v", err)
	}
	if len(preview.Items) != 2 || preview.Items[0].Prompt != "Which organelle makes ATP?" || preview.Items[1].Prompt != "Where is DNA kept?" {
		t.Fatalf("preview = %+v, want each question once, the first kept", preview.Items)
	}
}

func TestAnENEMQuestionKeepsWhereItCameFrom(t *testing.T) {
	f := newQuizFixture(t)
	original := mc("Qual processo libera O2?", 0, "Fotossíntese", "Respiração", "Fermentação")
	original.Area, original.Origin = "natureza", OriginENEM
	generated := mc("Onde ocorre a fotossíntese?", 1, "Núcleo", "Cloroplasto", "Ribossomo")
	generated.Area, generated.Origin = "natureza", OriginGenerated
	preview, err := f.service.CreateDraftOn(f.db.DB(), f.noteID, "ENEM", KindENEM, []ItemInput{original, generated})
	if err != nil {
		t.Fatalf("CreateDraftOn() error = %v", err)
	}
	if preview.Items[0].Origin != OriginENEM || preview.Items[1].Origin != OriginGenerated {
		t.Fatalf("preview = %+v, want the origin of each question", preview.Items)
	}
	if _, err := f.service.ConfirmDraft(preview.QuizID); err != nil {
		t.Fatal(err)
	}
	quiz, err := f.service.GetQuiz(preview.QuizID)
	if err != nil {
		t.Fatal(err)
	}
	edit := ItemInput{Type: ItemMultipleChoice, Prompt: "Onde ocorre a fotossíntese nas plantas?", Alternatives: generated.Alternatives, Area: "natureza"}
	updated, err := f.service.UpdateItem(quiz.Items[1].ID, edit)
	if err != nil {
		t.Fatal(err)
	}
	if updated.Origin != OriginGenerated {
		t.Fatalf("updated.Origin = %q, want %q", updated.Origin, OriginGenerated)
	}
	quiz, _ = f.service.GetQuiz(preview.QuizID)
	if quiz.Items[0].Origin != OriginENEM || quiz.Items[1].Origin != OriginGenerated {
		t.Fatalf("items = %+v, want the origin kept after an edit", quiz.Items)
	}
	view, err := f.service.StartAttempt(preview.QuizID)
	if err != nil {
		t.Fatal(err)
	}
	if view.Questions[0].Origin != OriginENEM || view.Questions[1].Origin != OriginGenerated {
		t.Fatalf("questions = %+v, want the origin while answering", view.Questions)
	}
}
