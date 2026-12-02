package chat

import (
	"bytes"
	"context"
	"database/sql"
	"errors"
	"log/slog"
	"strings"
	"sync"
	"testing"
	"time"

	"logbook/internal/ai"
	appinfra "logbook/internal/app"
	"logbook/internal/notes"
	"logbook/internal/testing/dbtest"
	"logbook/internal/workspace"
)

type recordingEmit struct {
	mu     sync.Mutex
	events []recordedEvent
}

type recordedEvent struct {
	name    string
	payload any
}

func (r *recordingEmit) record(event string, payload any) {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.events = append(r.events, recordedEvent{name: event, payload: payload})
}

func (r *recordingEmit) snapshot() []recordedEvent {
	r.mu.Lock()
	defer r.mu.Unlock()
	out := make([]recordedEvent, len(r.events))
	copy(out, r.events)
	return out
}

func (r *recordingEmit) reset() {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.events = nil
}

type errorCompleter struct {
	err error
}

func (e *errorCompleter) Converse(context.Context, string, ai.Conversation, func(string)) (string, error) {
	return "", e.err
}

type blockingCompleter struct {
	entered chan struct{}
	proceed chan struct{}
	reply   string
}

func newBlockingCompleter(reply string) *blockingCompleter {
	return &blockingCompleter{
		entered: make(chan struct{}),
		proceed: make(chan struct{}),
		reply:   reply,
	}
}

func (b *blockingCompleter) Converse(ctx context.Context, _ string, _ ai.Conversation, _ func(string)) (string, error) {
	select {
	case <-b.entered:
		// already signaled
	default:
		close(b.entered)
	}
	select {
	case <-b.proceed:
		return b.reply, nil
	case <-ctx.Done():
		return "", ctx.Err()
	}
}

type switchingWorkspaceProvider struct {
	mu        sync.Mutex
	workspace *workspace.Workspace
}

func (p *switchingWorkspaceProvider) Current() (*workspace.Workspace, error) {
	p.mu.Lock()
	defer p.mu.Unlock()
	return p.workspace, nil
}

func (p *switchingWorkspaceProvider) set(ws *workspace.Workspace) {
	p.mu.Lock()
	defer p.mu.Unlock()
	p.workspace = ws
}

func TestSend_emitsTokenThenDoneBeforeReturn(t *testing.T) {
	noteService, service, completer, fixture := newTestServices(t)
	rec := &recordingEmit{}
	service.SetEmit(rec.record)

	note, err := noteService.Create("Cells", "Mitochondria produce ATP.")
	if err != nil {
		t.Fatalf("Create() note error = %v", err)
	}

	got, err := service.Send(context.Background(), note.ID, "gemma3:4b", ModeAsk, "What do mitochondria do?", "")
	if err != nil {
		t.Fatalf("Send() error = %v", err)
	}

	events := rec.snapshot()
	var sawToken, sawDone bool
	var firstTokenIdx, doneIdx = -1, -1
	var donePayload DonePayload
	for i, ev := range events {
		switch ev.name {
		case EventToken:
			if firstTokenIdx < 0 {
				firstTokenIdx = i
			}
			sawToken = true
			payload, ok := ev.payload.(TokenPayload)
			if !ok {
				t.Fatalf("token payload type = %T, want TokenPayload", ev.payload)
			}
			if payload.ThreadID != got.ThreadID {
				t.Fatalf("token threadId = %d, want %d", payload.ThreadID, got.ThreadID)
			}
			if payload.MessageID != got.ID {
				t.Fatalf("token messageId = %d, want %d", payload.MessageID, got.ID)
			}
			if payload.NoteID != note.ID {
				t.Fatalf("token noteId = %d, want %d", payload.NoteID, note.ID)
			}
			if payload.Token == "" {
				t.Fatal("token payload must not be empty")
			}
		case EventDone:
			doneIdx = i
			sawDone = true
			var ok bool
			donePayload, ok = ev.payload.(DonePayload)
			if !ok {
				t.Fatalf("done payload type = %T, want DonePayload", ev.payload)
			}
		case EventError:
			t.Fatalf("unexpected %s event: %+v", EventError, ev.payload)
		}
	}
	if !sawToken {
		t.Fatalf("events = %+v, want at least one %s", events, EventToken)
	}
	if !sawDone {
		t.Fatalf("events = %+v, want %s", events, EventDone)
	}
	if firstTokenIdx < 0 || doneIdx < 0 || firstTokenIdx > doneIdx {
		t.Fatalf("event order = %+v, want %s before %s", events, EventToken, EventDone)
	}
	if donePayload.ThreadID != got.ThreadID || donePayload.MessageID != got.ID || donePayload.NoteID != note.ID {
		t.Fatalf("done payload = %+v, want threadId=%d messageId=%d noteId=%d", donePayload, got.ThreadID, got.ID, note.ID)
	}
	if got.Role != "assistant" || got.Body != completer.reply {
		t.Fatalf("Send() returned %+v, want assistant body %q", got, completer.reply)
	}
	if countAssistantMessagesForNote(t, fixture.DB(), note.ID) != 1 {
		t.Fatalf("assistant message count for note should be 1")
	}
}

func TestSend_validationFailures_emitGenericNoteScopedError(t *testing.T) {
	noteService, service, completer, fixture := newTestServices(t)
	rec := &recordingEmit{}
	service.SetEmit(rec.record)

	note, err := noteService.Create("Cells", "Body text.")
	if err != nil {
		t.Fatalf("Create() note error = %v", err)
	}

	cases := []struct {
		name    string
		model   string
		mode    string
		message string
	}{
		{name: "unknown mode", model: "gemma3:4b", mode: "debate", message: "Hello?"},
		{name: "unknown model", model: "phi3:mini", mode: ModeAsk, message: "Hello?"},
		{name: "empty message", model: "gemma3:4b", mode: ModeAsk, message: "  "},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			_, err := service.Send(context.Background(), note.ID, tc.model, tc.mode, tc.message, "")
			if err == nil {
				t.Fatal("Send() error = nil, want validation error")
			}
			if completer.calls != 0 {
				t.Fatalf("Completer.calls = %d, want 0", completer.calls)
			}

			var sawError bool
			for _, ev := range rec.snapshot() {
				if ev.name != EventError {
					t.Fatalf("unexpected event %s: %+v", ev.name, ev.payload)
				}
				payload, ok := ev.payload.(ErrorPayload)
				if !ok {
					t.Fatalf("error payload type = %T, want ErrorPayload", ev.payload)
				}
				sawError = true
				if payload.NoteID != note.ID {
					t.Fatalf("error NoteID = %d, want %d", payload.NoteID, note.ID)
				}
				if payload.Message != "chat send failed" {
					t.Fatalf("error message = %q, want generic chat send failed", payload.Message)
				}
				if strings.Contains(payload.Message, tc.mode) || strings.Contains(payload.Message, tc.model) {
					t.Fatalf("error payload leaked validation detail: %q", payload.Message)
				}
			}
			if !sawError {
				t.Fatalf("events = %+v, want %s", rec.snapshot(), EventError)
			}
			if countChatMessages(t, fixture.DB()) != 0 {
				t.Fatalf("chat_messages rows should be empty")
			}
			rec.reset()
		})
	}
}

func TestSend_completerError_emitsErrorAndNoAssistantRow(t *testing.T) {
	fixture := dbtest.NewWorkspace(t)
	provider := staticWorkspaceProvider{workspace: fixture.Workspace}
	noteService := notes.NewService(provider)
	completer := &errorCompleter{err: errors.New("model exploded with secret output")}
	service := NewService(provider, noteService, completer, nil)
	rec := &recordingEmit{}
	service.SetEmit(rec.record)

	note, err := noteService.Create("Cells", "Body text.")
	if err != nil {
		t.Fatalf("Create() note error = %v", err)
	}

	_, err = service.Send(context.Background(), note.ID, "gemma3:4b", ModeAsk, "Hello?", "")
	if err == nil {
		t.Fatal("Send() error = nil, want error")
	}

	events := rec.snapshot()
	var sawError, sawDone bool
	for _, ev := range events {
		switch ev.name {
		case EventError:
			sawError = true
			payload, ok := ev.payload.(ErrorPayload)
			if !ok {
				t.Fatalf("error payload type = %T, want ErrorPayload", ev.payload)
			}
			if payload.NoteID != note.ID {
				t.Fatalf("error NoteID = %d, want %d", payload.NoteID, note.ID)
			}
			if payload.Message == "" {
				t.Fatal("error payload message must not be empty")
			}
			if strings.Contains(payload.Message, "secret") || strings.Contains(payload.Message, "model exploded") {
				t.Fatalf("error payload leaked completer text: %q", payload.Message)
			}
		case EventDone:
			sawDone = true
		}
	}
	if !sawError {
		t.Fatalf("events = %+v, want %s", events, EventError)
	}
	if sawDone {
		t.Fatalf("events = %+v, must not emit %s on completer error", events, EventDone)
	}
	if countAssistantMessagesForNote(t, fixture.DB(), note.ID) != 0 {
		t.Fatalf("assistant messages for note should be 0 on completer error")
	}
}

func TestSend_logsOmitTokenText(t *testing.T) {
	const secretToken = "SECRET_TOKEN_stream_xyz"

	fixture := dbtest.NewWorkspace(t)
	provider := staticWorkspaceProvider{workspace: fixture.Workspace}
	noteService := notes.NewService(provider)
	completer := &fakeCompleter{reply: secretToken}

	var buf bytes.Buffer
	logger := slog.New(slog.NewJSONHandler(&buf, nil))
	service := NewService(provider, noteService, completer, logger)
	rec := &recordingEmit{}
	service.SetEmit(rec.record)

	note, err := noteService.Create("Cells", "Note body.")
	if err != nil {
		t.Fatalf("Create() note error = %v", err)
	}
	if _, err := service.Send(context.Background(), note.ID, "gemma3:4b", ModeAsk, "Hello?", ""); err != nil {
		t.Fatalf("Send() error = %v", err)
	}

	out := buf.String()
	if strings.Contains(out, secretToken) {
		t.Fatalf("log leaked token text: %s", out)
	}
	if !strings.Contains(out, "gemma3:4b") {
		t.Fatalf("log should include model id: %s", out)
	}
	if !strings.Contains(out, EventToken) && !strings.Contains(out, "chat event") {
		t.Fatalf("log should mention chat events: %s", out)
	}
}

func TestStartSend_returnsBeforeCompleterFinishes(t *testing.T) {
	noteService, service, _, fixture := newTestServices(t)
	blocker := newBlockingCompleter("Async assistant reply.")
	service.completer = blocker
	rec := &recordingEmit{}
	service.SetEmit(rec.record)

	ops := appinfra.NewOperations(nil)
	ops.SetWorkspace(fixture.WorkspacePath)
	service.SetJobStarter(ops)
	t.Cleanup(ops.CancelAllAndWait)

	note, err := noteService.Create("Cells", "Body text.")
	if err != nil {
		t.Fatalf("Create() note error = %v", err)
	}

	type startResult struct {
		jobID string
		err   error
	}
	started := make(chan startResult, 1)
	go func() {
		jobID, err := service.StartSend(context.Background(), note.ID, "gemma3:4b", ModeAsk, "Hello?", "")
		started <- startResult{jobID: jobID, err: err}
	}()

	select {
	case <-blocker.entered:
	case <-time.After(2 * time.Second):
		t.Fatal("completer was not invoked")
	}

	var result startResult
	select {
	case result = <-started:
	case <-time.After(100 * time.Millisecond):
		t.Fatal("StartSend did not return while completer was blocked")
	}
	if result.err != nil {
		t.Fatalf("StartSend() error = %v", result.err)
	}
	if result.jobID == "" {
		t.Fatal("StartSend() job id is empty")
	}

	close(blocker.proceed)

	deadline := time.After(2 * time.Second)
	for {
		events := rec.snapshot()
		for _, ev := range events {
			if ev.name == EventDone {
				payload, ok := ev.payload.(DonePayload)
				if !ok {
					t.Fatalf("done payload type = %T, want DonePayload", ev.payload)
				}
				if payload.JobID != result.jobID {
					t.Fatalf("done jobId = %q, want %q", payload.JobID, result.jobID)
				}
				if payload.NoteID != note.ID {
					t.Fatalf("done noteId = %d, want %d", payload.NoteID, note.ID)
				}
				for _, tokenEv := range events {
					if tokenEv.name != EventToken {
						continue
					}
					tokenPayload, ok := tokenEv.payload.(TokenPayload)
					if !ok {
						t.Fatalf("token payload type = %T, want TokenPayload", tokenEv.payload)
					}
					if tokenPayload.JobID != result.jobID {
						t.Fatalf("token jobId = %q, want %q", tokenPayload.JobID, result.jobID)
					}
				}
				return
			}
		}
		select {
		case <-deadline:
			t.Fatalf("timed out waiting for %s, events=%+v", EventDone, events)
		default:
			time.Sleep(10 * time.Millisecond)
		}
	}
}

func TestStartSend_errorIncludesJobID(t *testing.T) {
	fixture := dbtest.NewWorkspace(t)
	provider := staticWorkspaceProvider{workspace: fixture.Workspace}
	noteService := notes.NewService(provider)
	completer := &errorCompleter{err: errors.New("model exploded with secret output")}
	service := NewService(provider, noteService, completer, nil)
	rec := &recordingEmit{}
	service.SetEmit(rec.record)

	ops := appinfra.NewOperations(nil)
	ops.SetWorkspace(fixture.WorkspacePath)
	service.SetJobStarter(ops)
	t.Cleanup(ops.CancelAllAndWait)

	note, err := noteService.Create("Cells", "Body text.")
	if err != nil {
		t.Fatalf("Create() note error = %v", err)
	}

	jobID, err := service.StartSend(context.Background(), note.ID, "gemma3:4b", ModeAsk, "Hello?", "")
	if err != nil {
		t.Fatalf("StartSend() error = %v", err)
	}
	if jobID == "" {
		t.Fatal("StartSend() job id is empty")
	}

	deadline := time.After(2 * time.Second)
	for {
		for _, ev := range rec.snapshot() {
			if ev.name != EventError {
				continue
			}
			payload, ok := ev.payload.(ErrorPayload)
			if !ok {
				t.Fatalf("error payload type = %T, want ErrorPayload", ev.payload)
			}
			if payload.JobID != jobID {
				t.Fatalf("error jobId = %q, want %q", payload.JobID, jobID)
			}
			if payload.NoteID != note.ID {
				t.Fatalf("error noteId = %d, want %d", payload.NoteID, note.ID)
			}
			if strings.Contains(payload.Message, "secret") {
				t.Fatalf("error payload leaked completer text: %q", payload.Message)
			}
			return
		}
		select {
		case <-deadline:
			t.Fatalf("timed out waiting for %s, events=%+v", EventError, rec.snapshot())
		default:
			time.Sleep(10 * time.Millisecond)
		}
	}
}

func TestStartSend_cancelAllAndWaitStopsCompleterAndSkipsPersist(t *testing.T) {
	noteService, service, _, fixture := newTestServices(t)
	blocker := newBlockingCompleter("Should not persist.")
	service.completer = blocker
	rec := &recordingEmit{}
	service.SetEmit(rec.record)

	ops := appinfra.NewOperations(nil)
	ops.SetWorkspace(fixture.WorkspacePath)
	service.SetJobStarter(ops)

	note, err := noteService.Create("Cells", "Body text.")
	if err != nil {
		t.Fatalf("Create() note error = %v", err)
	}

	if _, err := service.StartSend(context.Background(), note.ID, "gemma3:4b", ModeAsk, "Hello?", ""); err != nil {
		t.Fatalf("StartSend() error = %v", err)
	}

	select {
	case <-blocker.entered:
	case <-time.After(2 * time.Second):
		t.Fatal("completer was not invoked")
	}

	ops.CancelAllAndWait()

	var count int
	if err := fixture.DB().QueryRow(`SELECT COUNT(*) FROM chat_messages`).Scan(&count); err != nil {
		t.Fatalf("count chat_messages: %v", err)
	}
	if count != 0 {
		t.Fatalf("chat_messages count = %d, want 0 after CancelAllAndWait", count)
	}
	for _, ev := range rec.snapshot() {
		if ev.name == EventDone {
			t.Fatalf("unexpected %s after cancel: %+v", EventDone, rec.snapshot())
		}
	}
}

func TestSend_pinsWorkspaceThroughCompleter(t *testing.T) {
	first := dbtest.NewWorkspace(t)
	second := dbtest.NewWorkspace(t)
	provider := &switchingWorkspaceProvider{workspace: first.Workspace}
	noteService := notes.NewService(provider)
	blocker := newBlockingCompleter("Pinned workspace reply.")
	service := NewService(provider, noteService, blocker, nil)

	note, err := noteService.Create("Cells", "Body text.")
	if err != nil {
		t.Fatalf("Create() note error = %v", err)
	}

	// Create a colliding note id in the replacement workspace so a wrong DB
	// write would succeed instead of failing loudly.
	provider.set(second.Workspace)
	if _, err := noteService.Create("Other", "Other body."); err != nil {
		t.Fatalf("Create() second note error = %v", err)
	}
	provider.set(first.Workspace)

	errCh := make(chan error, 1)
	go func() {
		_, err := service.Send(context.Background(), note.ID, "gemma3:4b", ModeAsk, "Hello?", "")
		errCh <- err
	}()

	select {
	case <-blocker.entered:
	case <-time.After(2 * time.Second):
		t.Fatal("completer was not invoked")
	}

	provider.set(second.Workspace)
	close(blocker.proceed)

	select {
	case err := <-errCh:
		if err != nil {
			t.Fatalf("Send() error = %v", err)
		}
	case <-time.After(2 * time.Second):
		t.Fatal("Send() did not finish")
	}

	if countAssistantMessagesForNote(t, first.DB(), note.ID) != 1 {
		t.Fatal("assistant message should persist in the pinned (first) workspace")
	}
	var secondCount int
	if err := second.DB().QueryRow(`SELECT COUNT(*) FROM chat_messages`).Scan(&secondCount); err != nil {
		t.Fatalf("count second chat_messages: %v", err)
	}
	if secondCount != 0 {
		t.Fatalf("replacement workspace chat_messages = %d, want 0", secondCount)
	}
}

func countAssistantMessagesForNote(t *testing.T, db *sql.DB, noteID int64) int {
	t.Helper()
	var count int
	err := db.QueryRow(`
		SELECT COUNT(*)
		FROM chat_messages m
		JOIN chat_threads t ON t.id = m.thread_id
		WHERE t.note_id = ? AND m.role = 'assistant'`,
		noteID,
	).Scan(&count)
	if err != nil {
		t.Fatalf("count assistant messages: %v", err)
	}
	return count
}

func TestChunkReply_preservesWhitespace(t *testing.T) {
	reply := "Line one.\n\n- item\n\tindented  code"
	chunks := chunkReply(reply)
	if got := strings.Join(chunks, ""); got != reply {
		t.Fatalf("joined chunks = %q, want original %q (chunks=%q)", got, reply, chunks)
	}
	if len(chunks) < 2 {
		t.Fatalf("chunks = %q, want multiple tokens", chunks)
	}
}

func TestSend_persistError_emitsErrorAndNoDone(t *testing.T) {
	noteService, service, _, fixture := newTestServices(t)
	blocker := newBlockingCompleter("Should not be persisted.")
	service.completer = blocker
	rec := &recordingEmit{}
	service.SetEmit(rec.record)

	note, err := noteService.Create("Cells", "Body text.")
	if err != nil {
		t.Fatalf("Create() note error = %v", err)
	}

	errCh := make(chan error, 1)
	go func() {
		_, err := service.Send(context.Background(), note.ID, "gemma3:4b", ModeAsk, "Hello?", "")
		errCh <- err
	}()

	select {
	case <-blocker.entered:
	case <-time.After(2 * time.Second):
		t.Fatal("completer was not invoked")
	}

	// Close after Completer entry so validation/note load succeeded, but persist fails.
	if err := fixture.Workspace.Close(); err != nil {
		t.Fatalf("Close() workspace error = %v", err)
	}
	close(blocker.proceed)

	select {
	case err := <-errCh:
		if err == nil {
			t.Fatal("Send() error = nil, want persist error")
		}
	case <-time.After(2 * time.Second):
		t.Fatal("Send() did not finish")
	}

	var sawError, sawDone, sawToken bool
	for _, ev := range rec.snapshot() {
		switch ev.name {
		case EventError:
			sawError = true
		case EventDone:
			sawDone = true
		case EventToken:
			sawToken = true
		}
	}
	if !sawError {
		t.Fatalf("events = %+v, want %s", rec.snapshot(), EventError)
	}
	if sawDone || sawToken {
		t.Fatalf("events = %+v, must not emit token/done after persist failure", rec.snapshot())
	}
}
