package notebooks

// SetInReview puts a notebook, or Loose notes (the empty name), in or out of
// the review. Its cards keep their schedule either way.
func (s *Service) SetInReview(name string, inReview bool) error {
	notebook, err := s.find(name)
	if err != nil {
		return err
	}
	source, err := s.source()
	if err != nil {
		return err
	}
	return source.repo.setOutOfReview(name, notebook.Color, !inReview)
}

// NotesOutOfReview returns the notes of the notebooks the review leaves out,
// sections included.
func (s *Service) NotesOutOfReview() ([]int64, error) {
	source, err := s.source()
	if err != nil {
		return nil, err
	}
	stored, err := source.repo.all()
	if err != nil {
		return nil, err
	}
	// Most workspaces leave nothing out: do not read the folders for them.
	if !anyOutOfReview(stored) {
		return nil, nil
	}
	shelf, err := s.List()
	if err != nil {
		return nil, err
	}
	var ids []int64
	for _, notebook := range shelf {
		if notebook.OutOfReview {
			ids = append(ids, notebook.allNoteIDs()...)
		}
	}
	return ids, nil
}

func anyOutOfReview(stored map[string]metadata) bool {
	for _, entry := range stored {
		if entry.outOfReview {
			return true
		}
	}
	return false
}

func (n Notebook) allNoteIDs() []int64 {
	ids := append([]int64{}, n.NoteIDs...)
	for _, section := range n.Sections {
		ids = append(ids, section.NoteIDs...)
	}
	return ids
}
