package main

import (
	"fmt"

	"logbook/internal/rag"
)

// RAGStatus is what the UI shows about the note index used by general chat.
type RAGStatus struct {
	IndexedNotes   int
	PendingSources int
	Sync           rag.SyncState
}

// GetRAGStatus reports the note index state.
func (a *App) GetRAGStatus() (RAGStatus, error) {
	if a.rag == nil || a.ragSync == nil {
		return RAGStatus{}, fmt.Errorf("retrieval service is not ready")
	}
	status, err := a.rag.IndexStatus()
	if err != nil {
		return RAGStatus{}, err
	}
	return RAGStatus{
		IndexedNotes:   status.IndexedNotes,
		PendingSources: status.PendingSources,
		Sync:           a.ragSync.State(),
	}, nil
}

// ReindexKnowledge rebuilds the note index in the background. Progress arrives
// through the rag:sync event.
func (a *App) ReindexKnowledge() error {
	if a.ragSync == nil {
		return fmt.Errorf("retrieval service is not ready")
	}
	return a.ragSync.Rebuild()
}
