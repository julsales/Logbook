package review

import "slices"

// NoteChoice says whether a note is in the general queue: it is only when both
// the note and its notebook are.
type NoteChoice struct {
	InReview         bool `json:"inReview"`
	NotebookInReview bool `json:"notebookInReview"`
}

// SetNoteInReview puts one note in or out of the general queue. Its cards keep
// their schedule either way, and a review of the note still covers them.
func (s *Service) SetNoteInReview(noteID int64, inReview bool) error {
	current, err := s.currentWorkspace()
	if err != nil {
		return err
	}
	return newRepository(current.DB()).setNoteOutOfReview(noteID, !inReview)
}

// NotesLeftOut lists the notes left out one by one, whatever their notebook.
func (s *Service) NotesLeftOut() ([]int64, error) {
	current, err := s.currentWorkspace()
	if err != nil {
		return nil, err
	}
	return newRepository(current.DB()).listNotesOutOfReview()
}

// NoteChoice reads the choice made for the note and for its notebook.
func (s *Service) NoteChoice(noteID int64) (NoteChoice, error) {
	current, err := s.currentWorkspace()
	if err != nil {
		return NoteChoice{}, err
	}
	out, err := newRepository(current.DB()).noteOutOfReview(noteID)
	if err != nil {
		return NoteChoice{}, err
	}
	leftOut, err := s.notesOfLeftOutNotebooks()
	if err != nil {
		return NoteChoice{}, err
	}
	return NoteChoice{InReview: !out, NotebookInReview: !slices.Contains(leftOut, noteID)}, nil
}
