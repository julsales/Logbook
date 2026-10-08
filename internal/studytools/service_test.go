package studytools

import (
	"errors"
	"strings"
	"testing"

	"logbook/internal/flashcards"
	"logbook/internal/notes"
	"logbook/internal/quizzes"
	"logbook/internal/review"
	"logbook/internal/testing/dbtest"
	"logbook/internal/workspace"
)

type testWorkspaceProvider struct{ current *workspace.Workspace }

func (p testWorkspaceProvider) Current() (*workspace.Workspace, error) { return p.current, nil }

func newStudyToolsFixture(t *testing.T) (*Service, *notes.Service, *flashcards.Service, *quizzes.Service, *dbtest.WorkspaceFixture) {
	t.Helper()
	fixture := dbtest.NewWorkspace(t)
	provider := testWorkspaceProvider{current: fixture.Workspace}
	noteService := notes.NewService(provider)
	reviewService := review.NewService(provider)
	cardService := flashcards.NewService(provider, reviewService)
	quizService := quizzes.NewService(provider)
	return NewService(provider, cardService, quizService), noteService, cardService, quizService, fixture
}

func testCandidate() Candidate {
	return Candidate{Kind: KindFlashcards, Items: []Item{
		{Front: "What is ATP?", Back: "Energy currency"},
		{Front: "Where is ATP made?", Back: "Mitochondria"},
		{Front: "What powers ATP synthase?", Back: "A proton gradient"},
	}}
}

func TestServiceProposeJSON_storesTypedPendingProposal(t *testing.T) {
	service, noteService, _, _, fixture := newStudyToolsFixture(t)
	note, err := noteService.Create("Energy", "ATP is produced in mitochondria.")
	if err != nil {
		t.Fatal(err)
	}
	payload := `{"kind":"flashcards","items":[{"front":" What is ATP? ","back":" Energy currency "},{"front":"Where is ATP made?","back":"Mitochondria"},{"front":"What powers ATP synthase?","back":"A proton gradient"}]}`
	proposal, err := service.ProposeJSON(note.ID, []byte(payload))
	if err != nil {
		t.Fatalf("ProposeJSON() error = %v", err)
	}
	if proposal.ID == 0 || proposal.NoteID != note.ID || proposal.Candidate.Kind != KindFlashcards {
		t.Fatalf("proposal = %+v", proposal)
	}
	if proposal.Candidate.Items[0].Front != "What is ATP?" {
		t.Fatalf("proposal item = %+v", proposal.Candidate.Items[0])
	}
	var kind, encoded string
	if err := fixture.DB().QueryRow(`SELECT kind, markdown FROM ai_study_artifacts WHERE id = ?`, proposal.ID).Scan(&kind, &encoded); err != nil {
		t.Fatal(err)
	}
	if kind != proposalKindFlashcards || !strings.Contains(encoded, `"kind":"flashcards"`) {
		t.Fatalf("stored proposal kind/payload = %q/%q", kind, encoded)
	}
}

func TestServiceConfirmFlashcards_consumesAtomicallyAndIsIdempotent(t *testing.T) {
	service, noteService, cardService, _, fixture := newStudyToolsFixture(t)
	note, err := noteService.Create("Energy", "ATP is produced in mitochondria.")
	if err != nil {
		t.Fatal(err)
	}
	proposal, err := service.Propose(note.ID, testCandidate())
	if err != nil {
		t.Fatal(err)
	}
	if _, err := service.ConfirmFlashcards(note.ID, proposal.ID); err != nil {
		t.Fatalf("ConfirmFlashcards() error = %v", err)
	}
	if _, err := service.ConfirmFlashcards(note.ID, proposal.ID); !errors.Is(err, ErrProposalNotFound) {
		t.Fatalf("second ConfirmFlashcards() error = %v, want %v", err, ErrProposalNotFound)
	}
	cards, err := cardService.ListByNote(note.ID)
	if err != nil {
		t.Fatal(err)
	}
	if len(cards) != 3 {
		t.Fatalf("cards = %d, want 3", len(cards))
	}
	var pending int
	if err := fixture.DB().QueryRow(`SELECT COUNT(*) FROM ai_study_artifacts WHERE id = ?`, proposal.ID).Scan(&pending); err != nil {
		t.Fatal(err)
	}
	if pending != 0 {
		t.Fatalf("pending proposal rows = %d, want 0", pending)
	}
}

func TestServiceStartQuiz_consumesProposalAndIsIdempotent(t *testing.T) {
	service, noteService, _, _, fixture := newStudyToolsFixture(t)
	note, err := noteService.Create("Energy", "ATP is produced in mitochondria.")
	if err != nil {
		t.Fatal(err)
	}
	candidate := testCandidate()
	candidate.Kind = KindQuiz
	for i := range candidate.Items {
		candidate.Items[i] = Item{Prompt: candidate.Items[i].Front, Answer: candidate.Items[i].Back}
	}
	proposal, err := service.Propose(note.ID, candidate)
	if err != nil {
		t.Fatal(err)
	}
	started, err := service.StartQuiz(note.ID, proposal.ID)
	if err != nil {
		t.Fatalf("StartQuiz() error = %v", err)
	}
	if len(started.Questions) != 3 {
		t.Fatalf("questions = %d, want 3", len(started.Questions))
	}
	if _, err := service.StartQuiz(note.ID, proposal.ID); !errors.Is(err, ErrProposalNotFound) {
		t.Fatalf("second StartQuiz() error = %v, want %v", err, ErrProposalNotFound)
	}
	var attempts int
	if err := fixture.DB().QueryRow(`SELECT COUNT(*) FROM quiz_attempts WHERE note_id = ?`, note.ID).Scan(&attempts); err != nil {
		t.Fatal(err)
	}
	if attempts != 1 {
		t.Fatalf("quiz attempts = %d, want 1", attempts)
	}
}

func TestConfirmFlashcards_missingProposalIsNotAlreadyConsumed(t *testing.T) {
	service, noteService, _, _, _ := newStudyToolsFixture(t)
	note, err := noteService.Create("Energy", "ATP is produced in mitochondria.")
	if err != nil {
		t.Fatal(err)
	}
	_, err = service.ConfirmFlashcards(note.ID, 999999)
	if !errors.Is(err, ErrProposalNotFound) || errors.Is(err, ErrAlreadyConsumed) {
		t.Fatalf("ConfirmFlashcards() error = %v, want %v", err, ErrProposalNotFound)
	}
}

func TestDismiss_deletesPendingProposalAndIsIdempotent(t *testing.T) {
	service, noteService, _, _, fixture := newStudyToolsFixture(t)
	note, err := noteService.Create("Energy", "ATP is produced in mitochondria.")
	if err != nil {
		t.Fatal(err)
	}
	other, err := noteService.Create("Other", "A different note.")
	if err != nil {
		t.Fatal(err)
	}
	proposal, err := service.Propose(note.ID, testCandidate())
	if err != nil {
		t.Fatal(err)
	}
	if err := service.Dismiss(other.ID, proposal.ID); !errors.Is(err, ErrWrongNote) {
		t.Fatalf("Dismiss() error = %v, want %v", err, ErrWrongNote)
	}
	if err := service.Dismiss(note.ID, proposal.ID); err != nil {
		t.Fatalf("Dismiss() error = %v", err)
	}
	if err := service.Dismiss(note.ID, proposal.ID); err != nil {
		t.Fatalf("second Dismiss() error = %v", err)
	}
	var pending int
	if err := fixture.DB().QueryRow(`SELECT COUNT(*) FROM ai_study_artifacts WHERE id = ?`, proposal.ID).Scan(&pending); err != nil {
		t.Fatal(err)
	}
	if pending != 0 {
		t.Fatalf("pending proposal rows = %d, want 0", pending)
	}
	if _, err := service.ConfirmFlashcards(note.ID, proposal.ID); !errors.Is(err, ErrProposalNotFound) {
		t.Fatalf("confirm after dismiss error = %v, want %v", err, ErrProposalNotFound)
	}
}

func TestServiceProposeFromInput_rejectsOversizedInputBeforePersistence(t *testing.T) {
	service, noteService, _, _, fixture := newStudyToolsFixture(t)
	note, err := noteService.Create("Energy", "ATP")
	if err != nil {
		t.Fatal(err)
	}
	if _, err := service.ProposeFromInput(note.ID, strings.Repeat("x", MaxInputBytes+1), testCandidate()); !errors.Is(err, ErrInputTooLarge) {
		t.Fatalf("ProposeFromInput() error = %v, want %v", err, ErrInputTooLarge)
	}
	var count int
	if err := fixture.DB().QueryRow(`SELECT COUNT(*) FROM ai_study_artifacts`).Scan(&count); err != nil {
		t.Fatal(err)
	}
	if count != 0 {
		t.Fatalf("artifacts = %d, want 0", count)
	}
}
