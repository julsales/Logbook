package generalchat

import (
	"context"
	"strings"
	"testing"

	"logbook/internal/chat"
	"logbook/internal/notes"
	"logbook/internal/rag"
	"logbook/internal/testing/dbtest"
)

type tokenEmbedder struct {
	calls int
}

func (e *tokenEmbedder) Embed(_ context.Context, _ string, texts []string) ([][]float32, error) {
	e.calls++
	out := make([][]float32, len(texts))
	for i, text := range texts {
		if strings.Contains(text, "TOKEN_A_ONLY") {
			out[i] = []float32{1, 0, 0}
			continue
		}
		out[i] = []float32{0, 0, 1}
	}
	return out, nil
}

func TestSend_documentCanContainIndexedKBToken(t *testing.T) {
	fixture := dbtest.NewWorkspace(t)
	provider := staticWorkspaceProvider{workspace: fixture.Workspace}
	noteService := notes.NewService(provider)
	ragService := rag.NewService(provider, nil)
	ragService.SetEmbedder(&tokenEmbedder{})

	const kbToken = "TOKEN_A_ONLY"
	result, err := fixture.DB().Exec(
		`INSERT INTO ai_source_documents (title, rel_path, content_hash) VALUES (?, ?, ?)`,
		"KB Doc", "kb/test/kb-hash-side.pdf", "kb-hash-side",
	)
	if err != nil {
		t.Fatalf("insert kb doc: %v", err)
	}
	kbID, err := result.LastInsertId()
	if err != nil {
		t.Fatalf("kb id: %v", err)
	}
	if err := ragService.IndexKB(kbID, "KB Doc", kbToken+" knowledge base only.", "kb-hash-side"); err != nil {
		t.Fatalf("IndexKB() error = %v", err)
	}
	if err := ragService.EmbedKB(context.Background(), kbID); err != nil {
		t.Fatalf("EmbedKB() error = %v", err)
	}

	generalCompleter := &fakeCompleter{reply: "general reply"}
	general := NewService(provider, ragService, generalCompleter, nil)
	if _, err := general.Send(context.Background(), "gemma3:4b", ModeAsk, kbToken+"?"); err != nil {
		t.Fatalf("Send() error = %v", err)
	}
	if !strings.Contains(generalCompleter.lastDocument, kbToken) {
		t.Fatalf("general chat document missing KB token: %q", generalCompleter.lastDocument)
	}

	note, err := noteService.Create("Active note", "This note does not copy the knowledge base.")
	if err != nil {
		t.Fatalf("Create() error = %v", err)
	}
	sideCompleter := &fakeCompleter{reply: "side reply"}
	side := chat.NewService(provider, noteService, sideCompleter, nil)
	if _, err := side.Send(context.Background(), note.ID, "gemma3:4b", chat.ModeAsk, "What is in this note?", ""); err != nil {
		t.Fatalf("chat.Send() error = %v", err)
	}
	if strings.Contains(sideCompleter.lastDocument, kbToken) {
		t.Fatalf("side chat document leaked KB token: %q", sideCompleter.lastDocument)
	}
}
