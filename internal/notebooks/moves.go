package notebooks

import (
	"errors"
	"fmt"
	"slices"

	"logbook/internal/notes"
)

// NoteMove says where one note of a move came from and where it went. Empty
// names are Loose notes.
type NoteMove struct {
	NoteID       int64  `json:"noteId"`
	FromNotebook string `json:"fromNotebook"`
	FromSection  string `json:"fromSection"`
	ToNotebook   string `json:"toNotebook"`
	ToSection    string `json:"toSection"`
}

// MoveBatch is one move of several notes. Passing it to UndoMove puts each
// note back where it was.
type MoveBatch struct {
	Moves []NoteMove `json:"moves"`
}

// MoveNotes moves a selection of notes into a notebook or section as one
// action. Every note must be on the shelf; when one move fails, the notes
// already moved go back, so the selection moves whole or not at all.
func (s *Service) MoveNotes(noteIDs []int64, notebook string, section string) (MoveBatch, error) {
	folder, err := s.Folder(notebook, section)
	if err != nil {
		return MoveBatch{}, err
	}
	noteIDs = notes.UniqueIDs(noteIDs)
	placements, err := s.placements(noteIDs)
	if err != nil {
		return MoveBatch{}, err
	}
	batch := MoveBatch{Moves: make([]NoteMove, 0, len(noteIDs))}
	for _, noteID := range noteIDs {
		moved, err := s.notes.MoveToFolder(noteID, folder)
		if err != nil {
			_, undoErr := s.UndoMove(batch)
			return MoveBatch{}, errors.Join(fmt.Errorf("move note %d: %w", noteID, err), undoErr)
		}
		from := placements[noteID]
		toNotebook, toSection := Placement(moved.SourcePath)
		batch.Moves = append(batch.Moves, NoteMove{
			NoteID: noteID, FromNotebook: from[0], FromSection: from[1], ToNotebook: toNotebook, ToSection: toSection,
		})
	}
	return batch, nil
}

// placements returns the notebook and section of each note, and refuses a
// note that is not on the shelf (unknown or in the trash).
func (s *Service) placements(noteIDs []int64) (map[int64][2]string, error) {
	paths, err := s.notes.Paths()
	if err != nil {
		return nil, err
	}
	known := make(map[int64][2]string, len(paths))
	for _, notePath := range paths {
		notebook, section := Placement(notePath.SourcePath)
		known[notePath.ID] = [2]string{notebook, section}
	}
	result := make(map[int64][2]string, len(noteIDs))
	for _, noteID := range noteIDs {
		placement, ok := known[noteID]
		if !ok {
			return nil, fmt.Errorf("note %d is not on the shelf", noteID)
		}
		result[noteID] = placement
	}
	return result, nil
}

// UndoMove puts each note of a batch back where it came from, last move
// first. A note whose notebook or section is gone goes to Loose notes. It
// returns the batch that undoes the undo.
func (s *Service) UndoMove(batch MoveBatch) (MoveBatch, error) {
	shelf, err := s.List()
	if err != nil {
		return MoveBatch{}, err
	}
	moves := slices.Clone(batch.Moves)
	slices.Reverse(moves)
	undone := MoveBatch{Moves: make([]NoteMove, 0, len(moves))}
	var failures []error
	for _, move := range moves {
		folder := existingFolder(shelf, move.FromNotebook, move.FromSection)
		moved, err := s.notes.MoveToFolder(move.NoteID, folder)
		if err != nil {
			failures = append(failures, fmt.Errorf("move note %d back: %w", move.NoteID, err))
			continue
		}
		notebook, section := Placement(moved.SourcePath)
		undone.Moves = append(undone.Moves, NoteMove{
			NoteID: move.NoteID, FromNotebook: move.ToNotebook, FromSection: move.ToSection, ToNotebook: notebook, ToSection: section,
		})
	}
	return undone, errors.Join(failures...)
}

// existingFolder returns the folder of a notebook and section that are still
// on the shelf, and the root (Loose notes) otherwise.
func existingFolder(shelf []Notebook, notebook string, section string) string {
	if notebook == "" {
		return ""
	}
	for _, entry := range shelf {
		if entry.Loose || entry.Name != notebook {
			continue
		}
		if section == "" {
			return notebook
		}
		for _, existing := range entry.Sections {
			if existing.Name == section {
				return notebook + "/" + section
			}
		}
	}
	return ""
}
