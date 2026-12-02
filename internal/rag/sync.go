package rag

import (
	"context"
	"crypto/sha256"
	"fmt"
	"strings"

	"logbook/internal/ai"
	"logbook/internal/notes"
)

// NoteSource lists and reads notes for incremental indexing.
type NoteSource interface {
	List() ([]notes.Summary, error)
	Get(id int64) (notes.Note, error)
}

// SyncReport describes one incremental indexing pass.
type SyncReport struct {
	// Indexed counts notes that were re-chunked because their content changed.
	Indexed int
	// Removed counts notes whose chunks were dropped because the note is gone.
	Removed int
	// Embedded counts sources that received new embeddings.
	Embedded int
	// Pending counts sources that still lack embeddings after the pass.
	Pending int
}

// SyncProgress reports how many steps of a pass are done.
type SyncProgress func(done, total int)

// IndexStatus summarizes the stored index for the UI.
type IndexStatus struct {
	IndexedNotes   int
	PendingSources int
}

// SetNotes sets the note source used by SyncNotes.
func (s *Service) SetNotes(source NoteSource) {
	s.notes = source
}

// SyncNotes brings the note index up to date: it re-chunks notes whose content
// hash changed, drops chunks of deleted notes, and embeds every chunk that has
// no vector for the current embedding model. Unchanged notes cost no model call.
func (s *Service) SyncNotes(ctx context.Context, progress SyncProgress) (SyncReport, error) {
	s.syncMu.Lock()
	defer s.syncMu.Unlock()

	var report SyncReport
	if s.notes == nil {
		return report, fmt.Errorf("note source not configured")
	}
	current, err := s.currentWorkspace()
	if err != nil {
		return report, err
	}
	repo := newRepository(current.DB())

	stale, removed, err := s.staleNotes(repo)
	if err != nil {
		return report, err
	}
	for _, id := range removed {
		if err := repo.deleteSource(SourceKindNote, id); err != nil {
			return report, err
		}
		report.Removed++
	}

	total := len(stale)
	done := 0
	step := func() {
		done++
		if progress != nil {
			progress(done, total)
		}
	}
	for _, id := range stale {
		if err := ctx.Err(); err != nil {
			return report, err
		}
		if err := s.reindexNote(repo, id); err != nil {
			return report, err
		}
		report.Indexed++
		step()
	}

	missing, err := repo.sourcesMissingEmbedding(ai.EmbedModel)
	if err != nil {
		return report, err
	}
	total += len(missing)
	for i, ref := range missing {
		if err := s.embedSource(ctx, ref.Kind, ref.ID); err != nil {
			report.Pending = len(missing) - i
			return report, err
		}
		report.Embedded++
		step()
	}
	return report, nil
}

// staleNotes returns the ids of notes whose stored hash differs from the
// current one (or that were never indexed and have text), and the ids of
// indexed notes that no longer exist. A blank note with no stored chunks is
// up to date.
func (s *Service) staleNotes(repo *repository) (stale []int64, removed []int64, err error) {
	summaries, err := s.notes.List()
	if err != nil {
		return nil, nil, fmt.Errorf("list notes for indexing: %w", err)
	}
	stored, err := repo.sourceHashes(SourceKindNote)
	if err != nil {
		return nil, nil, err
	}
	seen := make(map[int64]struct{}, len(summaries))
	for _, summary := range summaries {
		seen[summary.ID] = struct{}{}
		hash := summary.ContentHash
		if hash == "" {
			note, err := s.notes.Get(summary.ID)
			if err != nil {
				return nil, nil, fmt.Errorf("read note for indexing: %w", err)
			}
			hash = hashBody(note.BodyMarkdown)
		}
		storedHash, indexed := stored[summary.ID]
		if storedHash == hash {
			continue
		}
		if !indexed {
			blank, err := s.isBlankNote(summary.ID)
			if err != nil {
				return nil, nil, err
			}
			if blank {
				continue
			}
		}
		stale = append(stale, summary.ID)
	}
	for id := range stored {
		if _, ok := seen[id]; !ok {
			removed = append(removed, id)
		}
	}
	return stale, removed, nil
}

// isBlankNote reports whether a note has no indexable text. A blank note
// stores no chunks, so it never has a stored hash; without this check it would
// look stale on every pass.
func (s *Service) isBlankNote(id int64) (bool, error) {
	note, err := s.notes.Get(id)
	if err != nil {
		return false, fmt.Errorf("read note for indexing: %w", err)
	}
	return strings.TrimSpace(note.BodyMarkdown) == "", nil
}

func (s *Service) reindexNote(repo *repository, id int64) error {
	note, err := s.notes.Get(id)
	if err != nil {
		return fmt.Errorf("read note for indexing: %w", err)
	}
	hash := note.ContentHash
	if hash == "" {
		hash = hashBody(note.BodyMarkdown)
	}
	chunks := Chunk(strings.TrimSpace(note.BodyMarkdown))
	if err := repo.replaceSourceChunks(SourceKindNote, id, hash, chunks); err != nil {
		return err
	}
	if s.logger != nil {
		s.logger.Info("rag note reindexed", "note_id", id, "chunks", len(chunks))
	}
	return nil
}

// ResetNoteIndex drops every note chunk and embedding so the next SyncNotes
// rebuilds the note index from scratch. Source documents are left untouched.
func (s *Service) ResetNoteIndex() error {
	s.syncMu.Lock()
	defer s.syncMu.Unlock()
	current, err := s.currentWorkspace()
	if err != nil {
		return err
	}
	return newRepository(current.DB()).deleteKind(SourceKindNote)
}

// IndexStatus reports how much of the index is usable.
func (s *Service) IndexStatus() (IndexStatus, error) {
	current, err := s.currentWorkspace()
	if err != nil {
		return IndexStatus{}, err
	}
	repo := newRepository(current.DB())
	indexed, err := repo.countEmbeddedSources(SourceKindNote, ai.EmbedModel)
	if err != nil {
		return IndexStatus{}, err
	}
	missing, err := repo.sourcesMissingEmbedding(ai.EmbedModel)
	if err != nil {
		return IndexStatus{}, err
	}
	return IndexStatus{IndexedNotes: indexed, PendingSources: len(missing)}, nil
}

func hashBody(body string) string {
	sum := sha256.Sum256([]byte(body))
	return fmt.Sprintf("%x", sum)
}
