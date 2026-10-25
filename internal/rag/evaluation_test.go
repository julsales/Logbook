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
