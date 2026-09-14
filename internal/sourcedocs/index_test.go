package sourcedocs

import (
	"context"
	"fmt"
	"os"
	"path/filepath"
	"testing"

	"logbook/internal/ai"
	"logbook/internal/rag"
	"logbook/internal/testing/dbtest"
)

type testEmbedder struct {
	dims int
	err  error
}

func (e *testEmbedder) Embed(_ context.Context, _ string, texts []string) ([][]float32, error) {
	if e.err != nil {
		return nil, e.err
	}
	if e.dims == 0 {
		e.dims = 4
	}
	out := make([][]float32, len(texts))
	for i := range texts {
		vec := make([]float32, e.dims)
		vec[0] = float32(i + 1)
		out[i] = vec
	}
	return out, nil
}

func countKBChunks(t *testing.T, fixture *dbtest.WorkspaceFixture, sourceID int64) int {
	t.Helper()
	var count int
	if err := fixture.DB().QueryRow(
		`SELECT COUNT(*) FROM rag_chunks WHERE source_kind = ? AND source_id = ?`,
		rag.SourceKindKB, sourceID,
	).Scan(&count); err != nil {
		t.Fatalf("count rag_chunks: %v", err)
	}
	return count
}

func countKBEmbeddings(t *testing.T, fixture *dbtest.WorkspaceFixture, sourceID int64) int {
	t.Helper()
	var count int
	if err := fixture.DB().QueryRow(
		`SELECT COUNT(*)
		 FROM rag_chunks c
		 JOIN rag_embeddings e ON e.chunk_id = c.id
		 WHERE c.source_kind = ? AND c.source_id = ?`,
		rag.SourceKindKB, sourceID,
	).Scan(&count); err != nil {
		t.Fatalf("count rag_embeddings: %v", err)
	}
	return count
}

func newIndexedSourceDoc(t *testing.T, fixture *dbtest.WorkspaceFixture) (*Service, Document) {
	t.Helper()
	service := NewService(staticWorkspaceProvider{workspace: fixture.Workspace}, nil)
	service.extractText = func(string) (string, error) {
		return "KB UNIQUE_TOKEN_A_ONLY content for retrieval.", nil
	}
	ragService := rag.NewService(staticWorkspaceProvider{workspace: fixture.Workspace}, nil)
	ragService.SetEmbedder(&testEmbedder{dims: 4})
	service.SetKBIndexer(ragService)

	source := filepath.Join(t.TempDir(), "reference.pdf")
	if err := os.WriteFile(source, []byte("%PDF-1.4 reference document bytes"), 0o600); err != nil {
		t.Fatalf("WriteFile() error = %v", err)
	}
	doc, err := service.Import(source)
	if err != nil {
		t.Fatalf("Import() error = %v", err)
	}
	return service, doc
}

func TestIndexForRAG_persistsEmbeddings(t *testing.T) {
	fixture := dbtest.NewWorkspace(t)
	service, doc := newIndexedSourceDoc(t, fixture)

	if err := service.IndexForRAG(context.Background(), doc.ID); err != nil {
		t.Fatalf("IndexForRAG() error = %v", err)
	}

	chunkCount := countKBChunks(t, fixture, doc.ID)
	if chunkCount == 0 {
		t.Fatal("expected KB chunks after IndexForRAG")
	}
	embeddingCount := countKBEmbeddings(t, fixture, doc.ID)
	if embeddingCount != chunkCount {
		t.Fatalf("embedding count = %d, want %d (one per chunk)", embeddingCount, chunkCount)
	}

	var modelID string
	if err := fixture.DB().QueryRow(
		`SELECT e.model_id
		 FROM rag_chunks c
		 JOIN rag_embeddings e ON e.chunk_id = c.id
		 WHERE c.source_kind = ? AND c.source_id = ?
		 LIMIT 1`,
		rag.SourceKindKB, doc.ID,
	).Scan(&modelID); err != nil {
		t.Fatalf("query embedding model: %v", err)
	}
	if modelID != ai.EmbedModel {
		t.Fatalf("model_id = %q, want %q", modelID, ai.EmbedModel)
	}
}

func TestIndexForRAG_rollsBackChunksOnEmbedFailure(t *testing.T) {
	fixture := dbtest.NewWorkspace(t)
	service := NewService(staticWorkspaceProvider{workspace: fixture.Workspace}, nil)
	service.extractText = func(string) (string, error) {
		return "KB content that should not remain indexed without embeddings.", nil
	}
	ragService := rag.NewService(staticWorkspaceProvider{workspace: fixture.Workspace}, nil)
	ragService.SetEmbedder(&testEmbedder{err: fmt.Errorf("embed failed")})
	service.SetKBIndexer(ragService)

	source := filepath.Join(t.TempDir(), "reference.pdf")
	if err := os.WriteFile(source, []byte("%PDF-1.4 reference document bytes"), 0o600); err != nil {
		t.Fatalf("WriteFile() error = %v", err)
	}
	doc, err := service.Import(source)
	if err != nil {
		t.Fatalf("Import() error = %v", err)
	}

	if err := service.IndexForRAG(context.Background(), doc.ID); err == nil {
		t.Fatal("IndexForRAG() error = nil, want embed failure")
	}
	if countKBChunks(t, fixture, doc.ID) != 0 {
		t.Fatal("expected KB chunks removed after embed failure")
	}
	if countKBEmbeddings(t, fixture, doc.ID) != 0 {
		t.Fatal("expected no KB embeddings after embed failure")
	}
}
