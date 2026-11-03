package studytools

import (
	"database/sql"
	"encoding/json"
	"fmt"
	"time"
)

const (
	proposalKindFlashcards = "agent_flashcards"
	proposalKindQuiz       = "agent_quiz"
)

type pendingProposal struct {
	ID        int64
	NoteID    int64
	Kind      string
	Payload   string
	CreatedAt string
	UpdatedAt string
}

type proposalDB interface {
	Exec(query string, args ...any) (sql.Result, error)
	QueryRow(query string, args ...any) *sql.Row
}

func insertProposal(db proposalDB, noteID int64, kind string, candidate Candidate) (pendingProposal, error) {
	payload, err := json.Marshal(candidate)
	if err != nil {
		return pendingProposal{}, fmt.Errorf("encode study proposal: %w", err)
	}
	now := time.Now().UTC().Format(time.RFC3339Nano)
	result, err := db.Exec(`INSERT INTO ai_study_artifacts (note_id, kind, markdown, source_hash, created_at, updated_at) VALUES (?, ?, ?, '', ?, ?)`, noteID, kind, payload, now, now)
	if err != nil {
		return pendingProposal{}, fmt.Errorf("insert study proposal: %w", err)
	}
	id, err := result.LastInsertId()
	if err != nil {
		return pendingProposal{}, fmt.Errorf("resolve study proposal id: %w", err)
	}
	return pendingProposal{ID: id, NoteID: noteID, Kind: kind, Payload: string(payload), CreatedAt: now, UpdatedAt: now}, nil
}

func getProposal(db proposalDB, id int64) (pendingProposal, error) {
	var proposal pendingProposal
	err := db.QueryRow(`SELECT id, note_id, kind, markdown, created_at, updated_at FROM ai_study_artifacts WHERE id = ?`, id).Scan(&proposal.ID, &proposal.NoteID, &proposal.Kind, &proposal.Payload, &proposal.CreatedAt, &proposal.UpdatedAt)
	if err == sql.ErrNoRows {
		return pendingProposal{}, ErrProposalNotFound
	}
	if err != nil {
		return pendingProposal{}, fmt.Errorf("get study proposal: %w", err)
	}
	return proposal, nil
}

func deleteProposal(db proposalDB, id, noteID int64, kind string) error {
	result, err := db.Exec(`DELETE FROM ai_study_artifacts WHERE id = ? AND note_id = ? AND kind = ?`, id, noteID, kind)
	if err != nil {
		return fmt.Errorf("dismiss study proposal: %w", err)
	}
	deleted, err := result.RowsAffected()
	if err != nil {
		return fmt.Errorf("dismiss study proposal: %w", err)
	}
	if deleted == 0 {
		return ErrProposalNotFound
	}
	return nil
}

func consumeProposal(tx *sql.Tx, id, noteID int64, kind string) error {
	result, err := tx.Exec(`DELETE FROM ai_study_artifacts WHERE id = ? AND note_id = ? AND kind = ?`, id, noteID, kind)
	if err != nil {
		return fmt.Errorf("consume study proposal: %w", err)
	}
	deleted, err := result.RowsAffected()
	if err != nil {
		return fmt.Errorf("consume study proposal: %w", err)
	}
	if deleted == 0 {
		return ErrAlreadyConsumed
	}
	return nil
}
