package rag

import (
	"context"
	"fmt"
	"testing"
)

func TestEvaluationRankingPreservesProductionTopHitsWithoutResultCap(t *testing.T) {
	service, notes, _ := newTestService(t)
	service.embedder = &tokenEmbedder{}
	for i := 0; i < 25; i++ {
		note, err := notes.Create(fmt.Sprintf("Note %d", i), "TOKEN_A_ONLY material")
		if err != nil {
			t.Fatal(err)
		}
		indexAndEmbed(t, service, note)
	}
	all, err := service.RetrieveRanking(context.Background(), "TOKEN_A_ONLY")
	if err != nil {
		t.Fatal(err)
	}
	top, err := service.Retrieve(context.Background(), "TOKEN_A_ONLY", 8)
	if err != nil {
		t.Fatal(err)
	}
	if len(all) != 25 || len(top) != 8 {
		t.Fatalf("ranking=%d top=%d", len(all), len(top))
	}
	for i := range top {
		if top[i].ChunkID != all[i].ChunkID {
			t.Fatal("evaluation changed production order")
		}
	}
}

func TestEvaluationCorpusDistinguishesNoteAndKBWithTheSamePathAndText(t *testing.T) {
	service, notes, fixture := newTestService(t)
	service.embedder = &tokenEmbedder{}
	note, err := notes.Create("Same title", "TOKEN_A_ONLY identical material")
	if err != nil {
		t.Fatal(err)
	}
	indexAndEmbed(t, service, note)
	result, err := fixture.DB().Exec(`INSERT INTO ai_source_documents (title, rel_path) VALUES (?, ?)`, note.Title, note.SourcePath)
	if err != nil {
		t.Fatal(err)
	}
	id, err := result.LastInsertId()
	if err != nil {
		t.Fatal(err)
	}
	if err := service.IndexKB(id, note.Title, note.BodyMarkdown, "fixture"); err != nil {
		t.Fatal(err)
	}
	if err := service.EmbedKB(context.Background(), id); err != nil {
		t.Fatal(err)
	}
	corpus, err := service.EvaluationCorpus()
	if err != nil {
		t.Fatal(err)
	}
	if len(corpus) != 2 || corpus[0].EvaluationKey == "" || corpus[0].EvaluationKey == corpus[1].EvaluationKey {
		t.Fatal("note and KB sources share an evaluation identity")
	}
	if _, err := fixture.DB().Exec(`UPDATE notes SET source_path='' WHERE id=?`, note.ID); err != nil {
		t.Fatal(err)
	}
	if _, err := service.EvaluationCorpus(); err == nil {
		t.Fatal("missing persistent source identity accepted")
	}
}
