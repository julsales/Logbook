package generalchat

import (
	"context"
	"database/sql"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"testing"

	"logbook/internal/ai"
	"logbook/internal/rag"
)

func userTurns(messages ...string) []ai.Turn {
	var turns []ai.Turn
	for _, m := range messages {
		turns = append(turns, ai.Turn{Role: ai.RoleUser, Content: m}, ai.Turn{Role: ai.RoleAssistant, Content: "resposta"})
	}
	return turns
}

// lastReply is what chatmemory.Recall gives as LastReply for a history that
// keeps whole messages.
func lastReply(history []ai.Turn) string {
	if len(history) == 0 || history[len(history)-1].Role != ai.RoleAssistant {
		return ""
	}
	return history[len(history)-1].Content
}

func TestRetrievalQuery_walksBackToTheQuestionAFollowUpRefersTo(t *testing.T) {
	const question = "e a guerra mundial tem a ver com banana?"
	history := userTurns("massa", "kkkkkkkkkkkkkkkkkkkkkkkkk", question, "nenhuma delas?")
	if got, want := retrievalQuery("tem ctz?", history, lastReply(history)), question+"\nnenhuma delas?\nresposta\ntem ctz?"; got != want {
		t.Fatalf("retrievalQuery(tem ctz?) = %q, want %q", got, want)
	}
	history = append(history, userTurns("tem ctz?")...)
	if got, want := retrievalQuery("e eu perguntei?", history, lastReply(history)), question+"\nnenhuma delas?\ntem ctz?\nresposta\ne eu perguntei?"; got != want {
		t.Fatalf("retrievalQuery(e eu perguntei?) = %q, want %q", got, want)
	}
}

func TestRetrievalQuery_stopsAtTheBudgetOrThreeEarlierMessages(t *testing.T) {
	history := userTurns("primeira", "segunda", "terceira", "quarta", "quinta")
	if got := retrievalQuery("e?", history, lastReply(history)); got != "terceira\nquarta\nquinta\nresposta\ne?" {
		t.Fatalf("retrievalQuery = %q, want the three earlier messages", got)
	}
	long := userTurns("qual é a função da mitocôndria na célula eucarionte?", "outra pergunta")
	if got := retrievalQuery("e a membrana?", long, lastReply(long)); got != "qual é a função da mitocôndria na célula eucarionte?\noutra pergunta\nresposta\ne a membrana?" {
		t.Fatalf("retrievalQuery = %q", got)
	}
	if got := retrievalQuery("explique a fase clara da fotossíntese em detalhes", long, lastReply(long)); got != "explique a fase clara da fotossíntese em detalhes" {
		t.Fatalf("long message must be searched alone, got %q", got)
	}
}

// Julia's chat: the assistant offered Stalingrad or Midway, and "sim" and
// "começa" accepted it. The offer is only in the assistant's reply, so the
// follow-up must be searched with that reply.
func TestRetrievalQuery_includesTheReplyAFollowUpAnswers(t *testing.T) {
	const offer = "Você gostaria que eu lhe contasse sobre a Batalha de Estalingrado ou a Batalha de Midway?"
	history := []ai.Turn{
		{Role: ai.RoleUser, Content: "pt-br"},
		{Role: ai.RoleAssistant, Content: offer},
	}
	if got, want := retrievalQuery("sim", history, lastReply(history)), "pt-br\n"+offer+"\nsim"; got != want {
		t.Fatalf("retrievalQuery(sim) = %q, want %q", got, want)
	}
	long := strings.Repeat("a", rag.MaxChunkRunes) + " Começamos pela Batalha de Estalingrado."
	history = append(history, ai.Turn{Role: ai.RoleUser, Content: "sim"}, ai.Turn{Role: ai.RoleAssistant, Content: long})
	got := retrievalQuery("começa", history, lastReply(history))
	if !strings.HasSuffix(got, "Começamos pela Batalha de Estalingrado.\ncomeça") {
		t.Fatalf("retrievalQuery(começa) = %q, want the end of the previous reply before the message", got)
	}
	if len([]rune(got)) > rag.MaxChunkRunes+len("pt-br\nsim\ncomeça")+3 {
		t.Fatalf("previous reply was not capped: %d runes", len([]rune(got)))
	}
	if got := retrievalQuery("explique a fase clara da fotossíntese em detalhes", history, lastReply(history)); got != "explique a fase clara da fotossíntese em detalhes" {
		t.Fatalf("long message must be searched alone, got %q", got)
	}
}

func TestRelevantHits_dropsWeakAndDistantHits(t *testing.T) {
	hits := []rag.Hit{
		{SourceID: 1, Score: 0.71},
		{SourceID: 2, Score: 0.69},
		{SourceID: 3, Score: 0.58},
		{SourceID: 4, Score: 0.41},
	}
	got := relevantHits(hits)
	if len(got) != 2 || got[0].SourceID != 1 || got[1].SourceID != 2 {
		t.Fatalf("relevantHits = %+v, want the two within the margin", got)
	}
	if got := relevantHits([]rag.Hit{{SourceID: 1, Score: 0.45}, {SourceID: 2, Score: 0.44}}); len(got) != 0 {
		t.Fatalf("relevantHits under the floor = %+v, want none", got)
	}
}

// Small talk scored 0.45-0.49 against study notes in the calibration, under
// minNoteScore, so it is searched but gets no notes and no citations.
func TestSend_smallTalkGetsNoNotesOrCitations(t *testing.T) {
	retriever := &fakeRetriever{hits: []rag.Hit{{SourceKind: rag.SourceKindNote, SourceID: 1, Title: "Fotossíntese", Text: "FOTO_TEXT", Score: 0.47}}}
	completer := &fakeCompleter{reply: "haha"}
	service, _, fixture := newTestService(t, retriever, completer, nil)

	for _, message := range []string{"kkkk", "massa", "oi", "valeu"} {
		got, err := service.Send(context.Background(), "llama3.2:3b", ModeAsk, message)
		if err != nil {
			t.Fatalf("Send(%q) error = %v", message, err)
		}
		if completer.lastDocument != noSourcesDocument || len(got.Citations) != 0 {
			t.Fatalf("Send(%q): document = %q, citations = %+v; want no notes", message, completer.lastDocument, got.Citations)
		}
	}
	if n := countCitations(t, fixture.DB()); n != 0 {
		t.Fatalf("small talk stored %d citations", n)
	}
}

func TestSend_messageWithoutWordsSkipsRetrieval(t *testing.T) {
	retriever := &fakeRetriever{hits: photosynthesisHits()}
	completer := &fakeCompleter{reply: "😄"}
	service, _, fixture := newTestService(t, retriever, completer, nil)

	got, err := service.Send(context.Background(), "llama3.2:3b", ModeAsk, "😂😂 !!")
	if err != nil {
		t.Fatalf("Send() error = %v", err)
	}
	if retriever.calls != 0 || completer.lastDocument != noWordsDocument {
		t.Fatalf("Retrieve calls = %d, document = %q; want no search", retriever.calls, completer.lastDocument)
	}
	if len(got.Citations) != 0 || countCitations(t, fixture.DB()) != 0 {
		t.Fatalf("emoji-only message stored citations: %+v", got.Citations)
	}
}

func TestSend_noRelevantHitsSendsNoNotesAndNoCitations(t *testing.T) {
	retriever := &fakeRetriever{hits: []rag.Hit{{SourceKind: rag.SourceKindNote, SourceID: 1, Title: "Fotossíntese", Text: "Fase clara.", Score: 0.41}}}
	completer := &fakeCompleter{reply: "Não sei."}
	service, _, fixture := newTestService(t, retriever, completer, nil)

	got, err := service.Send(context.Background(), "llama3.2:3b", ModeAsk, "Qual é a capital da Austrália?")
	if err != nil {
		t.Fatalf("Send() error = %v", err)
	}
	if completer.lastDocument != noSourcesDocument || len(got.Citations) != 0 || countCitations(t, fixture.DB()) != 0 {
		t.Fatalf("document = %q, citations = %+v; want no notes", completer.lastDocument, got.Citations)
	}
}

func TestBuildDocument_numbersSourcesAndGroupsTheirChunks(t *testing.T) {
	doc := buildDocument([]rag.Hit{
		{SourceKind: rag.SourceKindNote, SourceID: 7, Title: "Segunda Guerra Mundial", Text: "Dia D."},
		{SourceKind: rag.SourceKindNote, SourceID: 9, Title: "Banana", Text: "Potássio."},
		{SourceKind: rag.SourceKindNote, SourceID: 7, Title: "Segunda Guerra Mundial", Text: "Fim em 1945."},
	})
	want := "Note 1: Segunda Guerra Mundial\nDia D.\n\nFim em 1945.\n\nNote 2: Banana\nPotássio."
	if doc != want {
		t.Fatalf("document = %q, want %q", doc, want)
	}
}

func countCitations(t *testing.T, db *sql.DB) int {
	t.Helper()
	var n int
	if err := db.QueryRow(`SELECT COUNT(*) FROM general_chat_citations`).Scan(&n); err != nil {
		t.Fatalf("count citations: %v", err)
	}
	return n
}

// scriptRetriever records each query. Queries about the war get the ranked
// hits; anything else gets them at small-talk scores.
type scriptRetriever struct {
	mu      sync.Mutex
	queries []string
	hits    []rag.Hit
}

func (r *scriptRetriever) Retrieve(_ context.Context, query string, _ int) ([]rag.Hit, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.queries = append(r.queries, query)
	if !strings.Contains(query, "guerra") {
		// Small talk against study notes, as in the calibration.
		low := append([]rag.Hit(nil), r.hits...)
		for i := range low {
			low[i].Score = 0.47
		}
		return low, nil
	}
	return append([]rag.Hit(nil), r.hits...), nil
}

// recordingClient sends through the real ai.ChatClient to a fake Ollama and
// keeps each conversation and each /api/chat request body.
type recordingClient struct {
	client   *ai.ChatClient
	convs    []ai.Conversation
	requests []ollamaRequest
}

type ollamaRequest struct {
	Messages []struct {
		Role    string `json:"role"`
		Content string `json:"content"`
	} `json:"messages"`
}

func (c *recordingClient) Converse(ctx context.Context, modelID string, conv ai.Conversation, onDelta func(string)) (string, error) {
	c.convs = append(c.convs, conv)
	return c.client.CompleteConversation(ctx, modelID, conv, onDelta)
}

func newRecordingClient(t *testing.T) *recordingClient {
	t.Helper()
	rec := &recordingClient{}
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/api/tags":
			_, _ = io.WriteString(w, `{"models":[]}`)
		case "/api/chat":
			body, _ := io.ReadAll(r.Body)
			var req ollamaRequest
			if err := json.Unmarshal(body, &req); err != nil {
				t.Errorf("decode /api/chat: %v", err)
			}
			rec.requests = append(rec.requests, req)
			reply := fmt.Sprintf("resposta %d", len(rec.requests))
			_ = json.NewEncoder(w).Encode(map[string]any{"message": map[string]string{"role": "assistant", "content": reply}, "done": true})
		default:
			http.NotFound(w, r)
		}
	}))
	t.Cleanup(srv.Close)
	rec.client = &ai.ChatClient{Host: "127.0.0.1:11434", CompletionsURL: srv.URL + "/v1/chat/completions", HTTPClient: srv.Client()}
	return rec
}

// Julia's conversation: small talk, a question mixing two notes, and short
// follow-ups about the conversation itself.
func TestSend_regressionSmallTalkAndFollowUpsStayOnTheConversation(t *testing.T) {
	retriever := &scriptRetriever{hits: []rag.Hit{
		{SourceKind: rag.SourceKindNote, SourceID: 1, ChunkID: 11, Title: "Segunda Guerra Mundial", Text: "GUERRA_TEXT Dia D em 1944.", Score: 0.71},
		{SourceKind: rag.SourceKindNote, SourceID: 2, ChunkID: 21, Title: "Banana", Text: "BANANA_TEXT rica em potássio.", Score: 0.69},
		{SourceKind: rag.SourceKindNote, SourceID: 3, ChunkID: 31, Title: "Fotossíntese", Text: "FOTO_TEXT fase clara.", Score: 0.41},
	}}
	client := newRecordingClient(t)
	service, _, fixture := newTestService(t, retriever, client, nil)

	const question = "e a guerra mundial tem a ver com banana?"
	messages := []string{"massa", "kkkkkkkkkkkkkkkkkkkkkkkkk", question, "nenhuma delas?", "tem ctz?", "e eu perguntei?"}
	for _, m := range messages {
		if _, err := service.Send(context.Background(), "gemma3:4b", ModeAsk, m); err != nil {
			t.Fatalf("Send(%q) error = %v", m, err)
		}
	}

	if len(retriever.queries) != len(messages) {
		t.Fatalf("retrieval queries = %q, want one per message", retriever.queries)
	}
	for _, q := range retriever.queries[3:] {
		if !strings.Contains(q, question) {
			t.Fatalf("follow-up query %q lost the question it refers to", q)
		}
	}
	var smallTalkCitations int
	if err := fixture.DB().QueryRow(`
		SELECT COUNT(*) FROM general_chat_citations c
		JOIN general_chat_messages a ON a.id = c.message_id
		JOIN general_chat_messages u ON u.id = a.id - 1
		WHERE u.body IN ('massa', 'kkkkkkkkkkkkkkkkkkkkkkkkk')`).Scan(&smallTalkCitations); err != nil {
		t.Fatalf("count small-talk citations: %v", err)
	}
	if smallTalkCitations != 0 {
		t.Fatalf("small talk stored %d citations", smallTalkCitations)
	}
	var weakCitations int
	if err := fixture.DB().QueryRow(`SELECT COUNT(*) FROM general_chat_citations WHERE source_id = 3`).Scan(&weakCitations); err != nil {
		t.Fatalf("count weak citations: %v", err)
	}
	if weakCitations != 0 {
		t.Fatalf("a hit under the floor was cited %d times", weakCitations)
	}

	last := client.requests[len(client.requests)-1]
	system := last.Messages[0]
	if system.Role != "system" || !strings.Contains(system.Content, "Each note is independent") || !strings.Contains(system.Content, "about the conversation itself") {
		t.Fatalf("system message lacks the independence and conversation rules: %q", system.Content)
	}
	turns := last.Messages[1 : len(last.Messages)-1]
	if len(turns) != 10 {
		t.Fatalf("earlier turns = %d, want the 10 messages of five exchanges", len(turns))
	}
	for i, turn := range turns {
		wantRole := ai.RoleUser
		if i%2 == 1 {
			wantRole = ai.RoleAssistant
		}
		if turn.Role != wantRole {
			t.Fatalf("turn %d role = %q, want %q", i, turn.Role, wantRole)
		}
		for _, noteText := range []string{"GUERRA_TEXT", "BANANA_TEXT", "FOTO_TEXT", ai.DocumentBegin} {
			if strings.Contains(turn.Content, noteText) {
				t.Fatalf("earlier turn %d carries notes: %q", i, turn.Content)
			}
		}
	}
	final := last.Messages[len(last.Messages)-1].Content
	if !strings.HasPrefix(final, "User's latest message:\ne eu perguntei?\n") || !strings.HasSuffix(final, "\ne eu perguntei?") {
		t.Fatalf("final message does not start and end with the latest message: %q", final)
	}
	guerra, banana := strings.Index(final, "Note 1: Segunda Guerra Mundial\nGUERRA_TEXT"), strings.Index(final, "Note 2: Banana\nBANANA_TEXT")
	if guerra < 0 || banana < guerra {
		t.Fatalf("notes are not numbered, titled blocks: %q", final)
	}
	if strings.Contains(final, "FOTO_TEXT") || strings.Contains(final, "Fotossíntese") {
		t.Fatalf("a hit under the floor was sent: %q", final)
	}
}

func TestSend_doesNotExpandQueryAfterUncitedSmallTalkOrSearchSingleRepeatedLetters(t *testing.T) {
	var queries []string
	retriever := &queryRecorderRetriever{
		fn: func(query string) []rag.Hit {
			queries = append(queries, query)
			// Simulate nomic-embed-text: "oi" and "io" score under floor, but concatenating
			// the previous uncited reply ("Oi. Como você está hoje?") pushes score over 0.60.
			if strings.Contains(query, "Como você está") {
				return []rag.Hit{{SourceKind: rag.SourceKindNote, SourceID: 1, Title: "2 Guerra mundial", Text: "GUERRA", Score: 0.65}}
			}
			return []rag.Hit{{SourceKind: rag.SourceKindNote, SourceID: 1, Title: "2 Guerra mundial", Text: "GUERRA", Score: 0.53}}
		},
	}
	completer := &fakeCompleter{reply: "Oi. Como você está hoje?"}
	service, _, _ := newTestService(t, retriever, completer, nil)

	if _, err := service.Send(context.Background(), "llama3.2:3b", ModeAsk, "oi"); err != nil {
		t.Fatalf("Send(oi) = %v", err)
	}
	got, err := service.Send(context.Background(), "llama3.2:3b", ModeAsk, "io")
	if err != nil {
		t.Fatalf("Send(io) = %v", err)
	}
	if len(queries) != 2 || queries[1] != "io" {
		t.Fatalf("queries = %q, want second query to be just %q without uncited reply", queries, "io")
	}
	if len(got.Citations) != 0 || completer.lastDocument != noSourcesDocument {
		t.Fatalf("Send(io) pulled notes %+v / %q; want none", got.Citations, completer.lastDocument)
	}

	// Single-letter noise without cited context must not query notes at all.
	before := len(queries)
	if _, err := service.Send(context.Background(), "llama3.2:3b", ModeAsk, "a"); err != nil {
		t.Fatalf("Send(a) = %v", err)
	}
	if len(queries) != before {
		t.Fatalf("Send(a) queried retriever (%q), want no search for single-letter noise without cited context", queries[before:])
	}
}

type queryRecorderRetriever struct {
	fn func(query string) []rag.Hit
}

func (r *queryRecorderRetriever) Retrieve(_ context.Context, query string, _ int) ([]rag.Hit, error) {
	return r.fn(query), nil
}
