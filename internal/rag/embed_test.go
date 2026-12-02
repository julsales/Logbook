package rag

import (
	"bytes"
	"context"
	"encoding/binary"
	"log/slog"
	"math"
	"strings"
	"testing"

	"logbook/internal/ai"
	"logbook/internal/notes"
	"logbook/internal/testing/dbtest"
)

type recordingEmbedder struct {
	calls  int
	texts  [][]string
	models []string
	dims   int
}

func (e *recordingEmbedder) Embed(_ context.Context, modelID string, texts []string) ([][]float32, error) {
	e.calls++
	e.models = append(e.models, modelID)
	e.texts = append(e.texts, append([]string(nil), texts...))
	if e.dims == 0 {
		e.dims = 4
	}
	out := make([][]float32, len(texts))
	for i := range texts {
		vec := make([]float32, e.dims)
		vec[0] = float32(e.calls)
		vec[1] = float32(i + 1)
		out[i] = vec
	}
	return out, nil
}

func (e *recordingEmbedder) textCount() int {
	n := 0
	for _, call := range e.texts {
		n += len(call)
	}
	return n
}

type storedEmbedding struct {
	chunkID int64
	text    string
	modelID string
	dims    int
	vector  []float32
}

func decodeLEFloat32(blob []byte) []float32 {
	n := len(blob) / 4
	out := make([]float32, n)
	for i := 0; i < n; i++ {
		out[i] = math.Float32frombits(binary.LittleEndian.Uint32(blob[i*4:]))
	}
	return out
}

func listNoteEmbeddings(t *testing.T, fixture *dbtest.WorkspaceFixture, noteID int64) []storedEmbedding {
	t.Helper()
	rows, err := fixture.DB().Query(
		`SELECT c.id, c.text, e.model_id, e.dims, e.vector
		 FROM rag_chunks c
		 JOIN rag_embeddings e ON e.chunk_id = c.id
		 WHERE c.source_kind = ? AND c.source_id = ?
		 ORDER BY c.chunk_index ASC`,
		SourceKindNote, noteID,
	)
	if err != nil {
		t.Fatalf("query rag_embeddings: %v", err)
	}
	defer rows.Close()

	var out []storedEmbedding
	for rows.Next() {
		var row storedEmbedding
		var blob []byte
		if err := rows.Scan(&row.chunkID, &row.text, &row.modelID, &row.dims, &blob); err != nil {
			t.Fatalf("scan rag_embeddings: %v", err)
		}
		row.vector = decodeLEFloat32(blob)
		out = append(out, row)
	}
	if err := rows.Err(); err != nil {
		t.Fatalf("iterate rag_embeddings: %v", err)
	}
	return out
}

func TestEmbedNote_persistsBlobsForNewChunks(t *testing.T) {
	service, noteService, fixture := newTestService(t)
	embedder := &recordingEmbedder{dims: 4}
	service.embedder = embedder

	note, err := noteService.Create("Cells", "# Biology\n\nUNIQUE_EMBED_TOKEN_alpha\n\nSupporting detail.")
	if err != nil {
		t.Fatalf("Create() error = %v", err)
	}
	if err := service.IndexNote(note); err != nil {
		t.Fatalf("IndexNote() error = %v", err)
	}

	chunks := listChunkTexts(t, fixture, note.ID)
	if len(chunks) == 0 {
		t.Fatal("expected chunks before EmbedNote")
	}

	if err := service.EmbedNote(context.Background(), note.ID); err != nil {
		t.Fatalf("EmbedNote() error = %v", err)
	}
	if embedder.textCount() != len(chunks) {
		t.Fatalf("Embedder text count = %d, want %d (once per new chunk)", embedder.textCount(), len(chunks))
	}
	for _, modelID := range embedder.models {
		if modelID != ai.EmbedModel {
			t.Fatalf("Embedder model = %q, want %q", modelID, ai.EmbedModel)
		}
	}

	stored := listNoteEmbeddings(t, fixture, note.ID)
	if len(stored) != len(chunks) {
		t.Fatalf("stored embeddings = %d, want %d", len(stored), len(chunks))
	}
	for _, row := range stored {
		if row.modelID != IndexModelKey {
			t.Fatalf("model_id = %q, want the index key %q", row.modelID, IndexModelKey)
		}
		if row.dims != 4 {
			t.Fatalf("dims = %d, want 4", row.dims)
		}
		if len(row.vector) != 4 {
			t.Fatalf("decoded vector len = %d, want 4", len(row.vector))
		}
	}
}

func TestEmbedNote_skipsUnchangedSourceHash(t *testing.T) {
	service, noteService, fixture := newTestService(t)
	embedder := &recordingEmbedder{dims: 4}
	service.embedder = embedder

	note, err := noteService.Create("Stable", "Unchanged body for embedding cache.")
	if err != nil {
		t.Fatalf("Create() error = %v", err)
	}
	if err := service.IndexNote(note); err != nil {
		t.Fatalf("IndexNote() error = %v", err)
	}
	if err := service.EmbedNote(context.Background(), note.ID); err != nil {
		t.Fatalf("EmbedNote() first error = %v", err)
	}
	firstCalls := embedder.calls
	if firstCalls == 0 {
		t.Fatal("expected Embedder to be called on first EmbedNote")
	}

	if err := service.EmbedNote(context.Background(), note.ID); err != nil {
		t.Fatalf("EmbedNote() second error = %v", err)
	}
	if embedder.calls != firstCalls {
		t.Fatalf("second EmbedNote called Embedder %d times, want %d (unchanged hash)", embedder.calls, firstCalls)
	}

	if stored := listNoteEmbeddings(t, fixture, note.ID); len(stored) == 0 {
		t.Fatal("expected persisted embeddings after skip")
	}
}

func TestEmbedNote_reembedsAfterHashChange(t *testing.T) {
	service, noteService, fixture := newTestService(t)
	embedder := &recordingEmbedder{dims: 4}
	service.embedder = embedder

	note, err := noteService.Create("Editable", "Original body token ORIGINAL_EMBED_ONLY.")
	if err != nil {
		t.Fatalf("Create() error = %v", err)
	}
	if err := service.IndexNote(note); err != nil {
		t.Fatalf("IndexNote(original) error = %v", err)
	}
	if err := service.EmbedNote(context.Background(), note.ID); err != nil {
		t.Fatalf("EmbedNote(original) error = %v", err)
	}
	if original := listNoteEmbeddings(t, fixture, note.ID); len(original) == 0 {
		t.Fatal("expected original embeddings")
	}

	updated := notes.Note{
		ID:           note.ID,
		BodyMarkdown: "Revised body token REVISED_EMBED_ONLY.",
		ContentHash:  "revised-embed-hash",
	}
	if err := service.IndexNote(updated); err != nil {
		t.Fatalf("IndexNote(revised) error = %v", err)
	}
	callsBefore := embedder.calls
	if err := service.EmbedNote(context.Background(), note.ID); err != nil {
		t.Fatalf("EmbedNote(revised) error = %v", err)
	}
	if embedder.calls <= callsBefore {
		t.Fatal("expected Embedder to be called again after hash change")
	}

	revised := listNoteEmbeddings(t, fixture, note.ID)
	if len(revised) == 0 {
		t.Fatal("expected revised embeddings")
	}
	combined := ""
	for _, row := range revised {
		if strings.Contains(row.text, "ORIGINAL_EMBED_ONLY") {
			t.Fatalf("stale original text still has an embedding: %q", row.text)
		}
		combined += row.text
	}
	if !strings.Contains(combined, "REVISED_EMBED_ONLY") {
		t.Fatalf("revised embeddings missing new token: %+v", revised)
	}
}

func TestRemoveNote_deletesChunksAndEmbeddings(t *testing.T) {
	service, noteService, fixture := newTestService(t)
	embedder := &recordingEmbedder{dims: 4}
	service.embedder = embedder

	note, err := noteService.Create("Removable", "Body that should vanish from the index.")
	if err != nil {
		t.Fatalf("Create() error = %v", err)
	}
	if err := service.IndexNote(note); err != nil {
		t.Fatalf("IndexNote() error = %v", err)
	}
	if err := service.EmbedNote(context.Background(), note.ID); err != nil {
		t.Fatalf("EmbedNote() error = %v", err)
	}

	if err := service.RemoveNote(note.ID); err != nil {
		t.Fatalf("RemoveNote() error = %v", err)
	}

	if texts := listChunkTexts(t, fixture, note.ID); len(texts) != 0 {
		t.Fatalf("chunk count after RemoveNote = %d, want 0", len(texts))
	}
	if stored := listNoteEmbeddings(t, fixture, note.ID); len(stored) != 0 {
		t.Fatalf("embedding count after RemoveNote = %d, want 0", len(stored))
	}
}

func TestEmbedNote_logsOmitTextsAndVectors(t *testing.T) {
	fixture := dbtest.NewWorkspace(t)
	provider := staticWorkspaceProvider{workspace: fixture.Workspace}
	noteService := notes.NewService(provider)

	var buf bytes.Buffer
	logger := slog.New(slog.NewJSONHandler(&buf, nil))
	service := NewService(provider, logger)
	embedder := &recordingEmbedder{dims: 4}
	service.embedder = embedder

	const planted = "SECRET_EMBED_BODY_token_xyz"
	note, err := noteService.Create("Secret", planted)
	if err != nil {
		t.Fatalf("Create() error = %v", err)
	}
	if err := service.IndexNote(note); err != nil {
		t.Fatalf("IndexNote() error = %v", err)
	}
	if err := service.EmbedNote(context.Background(), note.ID); err != nil {
		t.Fatalf("EmbedNote() error = %v", err)
	}

	out := buf.String()
	if strings.Contains(out, planted) {
		t.Fatalf("log leaked note body: %s", out)
	}
	for _, chunk := range Chunk(planted) {
		if chunk != "" && strings.Contains(out, chunk) {
			t.Fatalf("log leaked chunk text %q: %s", chunk, out)
		}
	}
	if strings.Contains(out, "vector") {
		t.Fatalf("log leaked vector key: %s", out)
	}
	if !strings.Contains(out, `"note_id"`) {
		t.Fatalf("log should include note_id: %s", out)
	}
	if !strings.Contains(out, ai.EmbedModel) {
		t.Fatalf("log should include model id: %s", out)
	}
}

func TestIndexNote_failedReindexKeepsEmbeddings(t *testing.T) {
	service, noteService, fixture := newTestService(t)
	embedder := &recordingEmbedder{dims: 4}
	service.embedder = embedder

	const originalToken = "ORIGINAL_EMBED_KEEP"
	note, err := noteService.Create("AtomicEmbed", originalToken+"\n\nKeep this embedding.")
	if err != nil {
		t.Fatalf("Create() error = %v", err)
	}
	if err := service.IndexNote(note); err != nil {
		t.Fatalf("IndexNote(original) error = %v", err)
	}
	if err := service.EmbedNote(context.Background(), note.ID); err != nil {
		t.Fatalf("EmbedNote(original) error = %v", err)
	}
	original := listNoteEmbeddings(t, fixture, note.ID)
	if len(original) == 0 {
		t.Fatal("expected embeddings before failed reindex")
	}

	if _, err := fixture.DB().Exec(`
CREATE TEMP TRIGGER rag_chunks_fail_insert
BEFORE INSERT ON rag_chunks
BEGIN
  SELECT RAISE(ABORT, 'forced insert failure');
END;`); err != nil {
		t.Fatalf("create failing insert trigger: %v", err)
	}

	revised := notes.Note{
		ID:           note.ID,
		BodyMarkdown: "REVISED_EMBED_DROP\n\nShould not persist.",
		ContentHash:  "revised-embed-fail",
	}
	if err := service.IndexNote(revised); err == nil {
		t.Fatal("IndexNote(revised) error = nil, want insert failure")
	}

	kept := listNoteEmbeddings(t, fixture, note.ID)
	if len(kept) != len(original) {
		t.Fatalf("embeddings after failed reindex = %d, want %d", len(kept), len(original))
	}
	combined := ""
	for _, row := range kept {
		combined += row.text + "\n"
	}
	if !strings.Contains(combined, originalToken) {
		t.Fatalf("failed reindex dropped original embedding text: %+v", kept)
	}
	if strings.Contains(combined, "REVISED_EMBED_DROP") {
		t.Fatalf("failed reindex persisted revised embedding text: %+v", kept)
	}
}
