package chat

import (
	"context"
	"errors"
	"sync"
	"testing"
	"time"

	"logbook/internal/ai"
	appinfra "logbook/internal/app"
	"logbook/internal/flashcards"
	"logbook/internal/notes"
	"logbook/internal/quizzes"
	"logbook/internal/review"
	"logbook/internal/studytools"
	"logbook/internal/testing/dbtest"
)

type fakeStudyToolClient struct {
	mu        sync.Mutex
	modelID   string
	kind      studytools.Kind
	input     string
	candidate studytools.Candidate
	onCall    func()
}

type cancelAfterCandidateClient struct {
	cancel context.CancelFunc
}

func TestNewService_defaultsToStructuredSchemaTransport(t *testing.T) {
	service := NewService(nil, nil, nil, nil)
	if service.studyToolTransport != StudyToolTransportStructuredSchema {
		t.Fatalf("study tool transport = %q, want %q", service.studyToolTransport, StudyToolTransportStructuredSchema)
	}
}

func (c *cancelAfterCandidateClient) ProposeWithToolCalling(_ context.Context, _ string, _ studytools.Kind, _ string) (studytools.Candidate, ai.Metrics, error) {
	c.cancel()
	return typedFlashcardCandidate(), ai.Metrics{}, nil
}

func (c *cancelAfterCandidateClient) ProposeWithStructuredOutput(_ context.Context, _ string, _ studytools.Kind, _ string) (studytools.Candidate, ai.Metrics, error) {
	c.cancel()
	return typedFlashcardCandidate(), ai.Metrics{}, nil
}

func (f *fakeStudyToolClient) ProposeWithToolCalling(_ context.Context, modelID string, kind studytools.Kind, input string) (studytools.Candidate, ai.Metrics, error) {
	f.mu.Lock()
	f.modelID, f.kind, f.input = modelID, kind, input
	onCall := f.onCall
	f.mu.Unlock()
	if onCall != nil {
		onCall()
	}
	return f.candidate, ai.Metrics{}, nil
}

func (f *fakeStudyToolClient) ProposeWithStructuredOutput(_ context.Context, modelID string, kind studytools.Kind, input string) (studytools.Candidate, ai.Metrics, error) {
	f.mu.Lock()
	f.modelID, f.kind, f.input = modelID, kind, input
	onCall := f.onCall
	f.mu.Unlock()
	if onCall != nil {
		onCall()
	}
	return f.candidate, ai.Metrics{}, nil
}

func TestProposeTypedAction_usesSelectedModelAndActiveSelection(t *testing.T) {
	fixture := dbtest.NewWorkspace(t)
	provider := staticWorkspaceProvider{workspace: fixture.Workspace}
	noteService := notes.NewService(provider)
	reviewService := review.NewService(provider)
	cardService := flashcards.NewService(provider, reviewService)
	quizService := quizzes.NewService(provider)
	client := &fakeStudyToolClient{candidate: typedFlashcardCandidate()}
	service := NewService(provider, noteService, &chatCompleter{}, nil)
	service.SetTypedStudyTools(client, studytools.NewService(provider, cardService, quizService))

	note, err := noteService.Create("Energy", "whole note body")
	if err != nil {
		t.Fatal(err)
	}
	proposal, err := service.ProposeTypedAction(context.Background(), note.ID, "qwen3:4b", ActionDraftFlashcards, "selected text")
	if err != nil {
		t.Fatalf("ProposeTypedAction() error = %v", err)
	}
	if proposal.ID == 0 || proposal.Candidate.Kind != studytools.KindFlashcards {
		t.Fatalf("proposal = %+v", proposal)
	}
	if client.modelID != "qwen3:4b" || client.input != "selected text" {
		t.Fatalf("client call = model %q input %q", client.modelID, client.input)
	}
}

func TestStartTypedAction_returnsImmediatelyAndEmitsTypedPreview(t *testing.T) {
	fixture := dbtest.NewWorkspace(t)
	provider := staticWorkspaceProvider{workspace: fixture.Workspace}
	noteService := notes.NewService(provider)
	reviewService := review.NewService(provider)
	cardService := flashcards.NewService(provider, reviewService)
	quizService := quizzes.NewService(provider)
	client := &fakeStudyToolClient{candidate: typedFlashcardCandidate()}
	service := NewService(provider, noteService, &chatCompleter{}, nil)
	service.SetTypedStudyTools(client, studytools.NewService(provider, cardService, quizService))
	ops := appinfra.NewOperations(nil)
	ops.SetWorkspace(fixture.WorkspacePath)
	t.Cleanup(ops.CancelAllAndWait)
	service.SetJobStarter(ops)
	rec := &recordingEmit{}
	service.SetEmit(rec.record)
	note, err := noteService.Create("Energy", "body")
	if err != nil {
		t.Fatal(err)
	}
	started := time.Now()
	jobID, err := service.StartTypedAction(context.Background(), note.ID, "qwen3:4b", ActionDraftFlashcards, "selection")
	if err != nil {
		t.Fatalf("StartTypedAction() error = %v", err)
	}
	if time.Since(started) > time.Second || jobID == "" {
		t.Fatalf("job did not return promptly: id=%q elapsed=%s", jobID, time.Since(started))
	}
	ev := waitForChatEvent(t, rec, EventActionDone)
	payload, ok := ev.payload.(ActionDonePayload)
	if !ok || payload.Proposal == nil || payload.Proposal.Candidate.Kind != studytools.KindFlashcards {
		t.Fatalf("typed payload = %#v", ev.payload)
	}
}

func TestTypedStudyToolConsumption_isAtomicAndNoteScoped(t *testing.T) {
	fixture := dbtest.NewWorkspace(t)
	provider := staticWorkspaceProvider{workspace: fixture.Workspace}
	noteService := notes.NewService(provider)
	reviewService := review.NewService(provider)
	cardService := flashcards.NewService(provider, reviewService)
	quizService := quizzes.NewService(provider)
	tools := studytools.NewService(provider, cardService, quizService)
	service := NewService(provider, noteService, &chatCompleter{}, nil)
	service.SetTypedStudyTools(&fakeStudyToolClient{candidate: typedFlashcardCandidate()}, tools)
	note, err := noteService.Create("Energy", "body")
	if err != nil {
		t.Fatal(err)
	}
	proposal, err := tools.Propose(note.ID, typedFlashcardCandidate())
	if err != nil {
		t.Fatal(err)
	}
	if err := service.ConfirmTypedFlashcards(context.Background(), note.ID+1, proposal.ID); !errors.Is(err, studytools.ErrWrongNote) {
		t.Fatalf("wrong-note confirm error = %v", err)
	}
	if err := service.ConfirmTypedFlashcards(context.Background(), note.ID, proposal.ID); err != nil {
		t.Fatalf("confirm error = %v", err)
	}
	if err := service.ConfirmTypedFlashcards(context.Background(), note.ID, proposal.ID); !errors.Is(err, studytools.ErrProposalNotFound) {
		t.Fatalf("second confirm error = %v", err)
	}
}

func TestProposeTypedAction_workspaceSwapDuringGenerationDoesNotPersistNewWorkspace(t *testing.T) {
	first := dbtest.NewWorkspace(t)
	second := dbtest.NewWorkspace(t)
	provider := &switchingWorkspaceProvider{workspace: first.Workspace}
	noteService := notes.NewService(provider)
	reviewService := review.NewService(provider)
	cardService := flashcards.NewService(provider, reviewService)
	quizService := quizzes.NewService(provider)
	tools := studytools.NewService(provider, cardService, quizService)
	client := &fakeStudyToolClient{candidate: typedFlashcardCandidate(), onCall: func() { provider.set(second.Workspace) }}
	service := NewService(provider, noteService, &chatCompleter{}, nil)
	service.SetTypedStudyTools(client, tools)
	note, err := noteService.Create("Energy", "body")
	if err != nil {
		t.Fatal(err)
	}
	if _, err := service.ProposeTypedAction(context.Background(), note.ID, "qwen3:4b", ActionDraftFlashcards, "selection"); !errors.Is(err, ErrWorkspaceChanged) {
		t.Fatalf("ProposeTypedAction() error = %v, want ErrWorkspaceChanged", err)
	}
	var firstCount, secondCount int
	_ = first.DB().QueryRow(`SELECT COUNT(*) FROM ai_study_artifacts`).Scan(&firstCount)
	_ = second.DB().QueryRow(`SELECT COUNT(*) FROM ai_study_artifacts`).Scan(&secondCount)
	if firstCount != 0 || secondCount != 0 {
		t.Fatalf("artifacts after workspace swap = first:%d second:%d, want no cross-workspace persistence", firstCount, secondCount)
	}
}

func TestProposeTypedAction_cancellationAfterGenerationDoesNotPersist(t *testing.T) {
	fixture := dbtest.NewWorkspace(t)
	provider := staticWorkspaceProvider{workspace: fixture.Workspace}
	noteService := notes.NewService(provider)
	reviewService := review.NewService(provider)
	cardService := flashcards.NewService(provider, reviewService)
	quizService := quizzes.NewService(provider)
	tools := studytools.NewService(provider, cardService, quizService)
	ctx, cancel := context.WithCancel(context.Background())
	client := &cancelAfterCandidateClient{cancel: cancel}
	service := NewService(provider, noteService, &chatCompleter{}, nil)
	service.SetTypedStudyTools(client, tools)
	note, err := noteService.Create("Energy", "body")
	if err != nil {
		t.Fatal(err)
	}
	_, err = service.ProposeTypedAction(ctx, note.ID, "qwen3:4b", ActionDraftFlashcards, "selection")
	if !errors.Is(err, context.Canceled) {
		t.Fatalf("ProposeTypedAction() error = %v, want context.Canceled", err)
	}
	var count int
	if err := fixture.DB().QueryRow(`SELECT COUNT(*) FROM ai_study_artifacts`).Scan(&count); err != nil {
		t.Fatal(err)
	}
	if count != 0 {
		t.Fatalf("artifacts after cancellation = %d, want 0", count)
	}
}

type blockingStudyToolClient struct{}

func (blockingStudyToolClient) ProposeWithToolCalling(ctx context.Context, _ string, _ studytools.Kind, _ string) (studytools.Candidate, ai.Metrics, error) {
	<-ctx.Done()
	return studytools.Candidate{}, ai.Metrics{}, ctx.Err()
}

func (blockingStudyToolClient) ProposeWithStructuredOutput(ctx context.Context, _ string, _ studytools.Kind, _ string) (studytools.Candidate, ai.Metrics, error) {
	<-ctx.Done()
	return studytools.Candidate{}, ai.Metrics{}, ctx.Err()
}

func TestStartTypedAction_cancelDoesNotPersistProposal(t *testing.T) {
	fixture := dbtest.NewWorkspace(t)
	provider := staticWorkspaceProvider{workspace: fixture.Workspace}
	noteService := notes.NewService(provider)
	reviewService := review.NewService(provider)
	cardService := flashcards.NewService(provider, reviewService)
	quizService := quizzes.NewService(provider)
	tools := studytools.NewService(provider, cardService, quizService)
	service := NewService(provider, noteService, &chatCompleter{}, nil)
	service.SetTypedStudyTools(blockingStudyToolClient{}, tools)
	ops := appinfra.NewOperations(nil)
	ops.SetWorkspace(fixture.WorkspacePath)
	t.Cleanup(ops.CancelAllAndWait)
	service.SetJobStarter(ops)
	rec := &recordingEmit{}
	service.SetEmit(rec.record)
	note, err := noteService.Create("Energy", "body")
	if err != nil {
		t.Fatal(err)
	}
	jobID, err := service.StartTypedAction(context.Background(), note.ID, "qwen3:4b", ActionDraftFlashcards, "selection")
	if err != nil {
		t.Fatalf("StartTypedAction() error = %v", err)
	}
	ops.Cancel(jobID)
	ev := waitForChatEvent(t, rec, EventActionError)
	payload, ok := ev.payload.(ActionErrorPayload)
	if !ok || payload.JobID != jobID || payload.NoteID != note.ID {
		t.Fatalf("cancel payload = %#v", ev.payload)
	}
	var count int
	if err := fixture.DB().QueryRow(`SELECT COUNT(*) FROM ai_study_artifacts`).Scan(&count); err != nil {
		t.Fatal(err)
	}
	if count != 0 {
		t.Fatalf("artifacts after cancel = %d, want 0", count)
	}
}

func typedFlashcardCandidate() studytools.Candidate {
	return studytools.Candidate{Kind: studytools.KindFlashcards, Items: []studytools.Item{
		{Front: "What is ATP?", Back: "Energy currency"},
		{Front: "Where is ATP made?", Back: "Mitochondria"},
		{Front: "What powers ATP synthase?", Back: "A proton gradient"},
	}}
}
