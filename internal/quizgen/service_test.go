package quizgen

import (
	"bytes"
	"context"
	"log/slog"
	"strings"
	"sync"
	"testing"
	"time"

	"logbook/internal/notes"
	"logbook/internal/quizzes"
	"logbook/internal/testing/dbtest"
	"logbook/internal/workspace"
)

type staticWorkspace struct{ ws *workspace.Workspace }

func (p staticWorkspace) Current() (*workspace.Workspace, error) { return p.ws, nil }

type fakeJobs struct{ done chan error }

func (j *fakeJobs) Start(_, _ string, run func(context.Context, func(int, int, string)) (string, error)) (string, error) {
	j.done = make(chan error, 1)
	go func() {
		_, err := run(context.Background(), func(int, int, string) {})
		j.done <- err
	}()
	return "job-7", nil
}

func (j *fakeJobs) wait(t *testing.T) {
	t.Helper()
	select {
	case <-j.done:
	case <-time.After(10 * time.Second):
		t.Fatal("quiz generation job did not finish")
	}
}

type recordedEvent struct {
	name    string
	payload any
}

type fakeENEM struct {
	available bool
	started   int64
}

func (f *fakeENEM) QuizAvailable() bool { return f.available }
func (f *fakeENEM) StartQuizGeneration(noteID int64, _ string) (string, error) {
	f.started = noteID
	return "enem-job", nil
}

type serviceHarness struct {
	service *Service
	quizzes *quizzes.Service
	jobs    *fakeJobs
	noteID  int64
	logs    *bytes.Buffer
	mu      sync.Mutex
	events  []recordedEvent
}

const noteBody = "Mitochondria are the organelles that make ATP for the cell."

func newServiceHarness(t *testing.T, client Completer) *serviceHarness {
	t.Helper()
	fixture := dbtest.NewWorkspace(t)
	provider := staticWorkspace{fixture.Workspace}
	noteService := notes.NewService(provider)
	note, err := noteService.Create("Cell energy", noteBody)
	if err != nil {
		t.Fatalf("Create() note error = %v", err)
	}
	logs := &bytes.Buffer{}
	quizService := quizzes.NewService(provider)
	h := &serviceHarness{quizzes: quizService, jobs: &fakeJobs{}, noteID: note.ID, logs: logs}
	h.service = NewService(provider, noteService, quizService, client, slog.New(slog.NewTextHandler(logs, nil)))
	h.service.SetJobStarter(h.jobs)
	h.service.SetEmit(func(name string, payload any) {
		h.mu.Lock()
		defer h.mu.Unlock()
		h.events = append(h.events, recordedEvent{name, payload})
	})
	return h
}

func TestGenerationStoresADraftAndAnnouncesItsPreview(t *testing.T) {
	client := &fakeCompleter{replies: map[string]string{"mc": mcReply, "typed": typedReply}}
	h := newServiceHarness(t, client)
	jobID, err := h.service.StartGeneration(Request{NoteID: h.noteID, ModelID: "gemma3:4b", Kind: quizzes.KindGeneral})
	if err != nil || jobID != "job-7" {
		t.Fatalf("StartGeneration() = %q, %v", jobID, err)
	}
	h.jobs.wait(t)
	if len(h.events) != 1 || h.events[0].name != EventGenerationDone {
		t.Fatalf("events = %+v, want one %s", h.events, EventGenerationDone)
	}
	done := h.events[0].payload.(GenerationDone)
	if done.JobID != "job-7" || done.NoteID != h.noteID || done.Kind != quizzes.KindGeneral || len(done.Draft.Items) != 2 || done.Rejected != 1 || done.Draft.Title != "Cell energy" {
		t.Fatalf("done = %+v", done)
	}
	if client.calls[0].document != noteBody {
		t.Fatalf("document = %q, want the note body", client.calls[0].document)
	}
	if !strings.Contains(client.calls[0].instructions, "5 ") || !strings.Contains(client.calls[1].instructions, "3 ") {
		t.Fatal("default counts are not 5 multiple choice and 3 typed")
	}
	if list, _ := h.quizzes.ListQuizzes(h.noteID); len(list) != 0 {
		t.Fatalf("generated quiz saved before confirmation: %+v", list)
	}
	for _, secret := range []string{noteBody, "Which organelle makes ATP?", "From the note.", "Mitochondria"} {
		if strings.Contains(h.logs.String(), secret) {
			t.Fatalf("logs leak %q:\n%s", secret, h.logs.String())
		}
	}
	if !strings.Contains(h.logs.String(), "quiz generation finished") {
		t.Fatalf("logs = %s, want the aggregate finish line", h.logs.String())
	}
}

func TestGenerationFromASelectionAsksAboutThatTextOnly(t *testing.T) {
	cases := []struct{ name, selection, document string }{
		{"selected text", "  organelles that make ATP \n", "organelles that make ATP"},
		{"blank selection", " \n ", noteBody},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			client := &fakeCompleter{replies: map[string]string{"mc": mcReply}}
			h := newServiceHarness(t, client)
			request := Request{NoteID: h.noteID, ModelID: "gemma3:4b", MultipleChoice: 1, Selection: tc.selection}
			if _, err := h.service.StartGeneration(request); err != nil {
				t.Fatal(err)
			}
			h.jobs.wait(t)
			if len(client.calls) != 1 || client.calls[0].document != tc.document {
				t.Fatalf("calls = %+v, want the document %q", client.calls, tc.document)
			}
		})
	}
}

func TestGenerationFailureIsAnErrorEventWithAPlainMessage(t *testing.T) {
	client := &fakeCompleter{replies: map[string]string{"mc": "no json here " + noteBody, "typed": "{}"}}
	h := newServiceHarness(t, client)
	if _, err := h.service.StartGeneration(Request{NoteID: h.noteID, ModelID: "gemma3:4b", MultipleChoice: 2, Typed: 1}); err != nil {
		t.Fatal(err)
	}
	h.jobs.wait(t)
	if len(h.events) != 1 || h.events[0].name != EventGenerationError {
		t.Fatalf("events = %+v", h.events)
	}
	failed := h.events[0].payload.(GenerationError)
	if failed.JobID != "job-7" || !strings.Contains(failed.Message, "no usable questions") || strings.Contains(failed.Message, noteBody) {
		t.Fatalf("error = %+v", failed)
	}
	if strings.Contains(h.logs.String(), noteBody) {
		t.Fatalf("logs leak the note: %s", h.logs.String())
	}
}

func TestStartGenerationRejectsBadRequests(t *testing.T) {
	h := newServiceHarness(t, &fakeCompleter{})
	for name, req := range map[string]Request{
		"bad model":    {NoteID: h.noteID, ModelID: "bad model!"},
		"too many":     {NoteID: h.noteID, ModelID: "gemma3:4b", MultipleChoice: MaxItemsPerType + 1},
		"negative":     {NoteID: h.noteID, ModelID: "gemma3:4b", Typed: -1},
		"unknown kind": {NoteID: h.noteID, ModelID: "gemma3:4b", Kind: "essay"},
		"missing note": {NoteID: 9999, ModelID: "gemma3:4b"},
		"enem missing": {NoteID: h.noteID, ModelID: "gemma3:4b", Kind: quizzes.KindENEM},
	} {
		if _, err := h.service.StartGeneration(req); err == nil {
			t.Fatalf("%s: StartGeneration() succeeded", name)
		}
	}
}

func TestENEMQuizzesNeedTheENEMModel(t *testing.T) {
	h := newServiceHarness(t, &fakeCompleter{})
	enem := &fakeENEM{}
	h.service.SetENEM(enem)
	status := h.service.Status()
	if status.ENEMAvailable || status.ENEMMessage == "" {
		t.Fatalf("status = %+v, want ENEM unavailable with a message", status)
	}
	if _, err := h.service.StartGeneration(Request{NoteID: h.noteID, ModelID: "gemma3:4b", Kind: quizzes.KindENEM}); err != ErrENEMModelMissing {
		t.Fatalf("StartGeneration(enem) error = %v, want ErrENEMModelMissing", err)
	}
	enem.available = true
	if status := h.service.Status(); !status.ENEMAvailable || status.ENEMMessage != "" {
		t.Fatalf("status = %+v", status)
	}
	jobID, err := h.service.StartGeneration(Request{NoteID: h.noteID, ModelID: "gemma3:4b", Kind: quizzes.KindENEM})
	if err != nil || jobID != "enem-job" || enem.started != h.noteID {
		t.Fatalf("StartGeneration(enem) = %q, %v", jobID, err)
	}
}
