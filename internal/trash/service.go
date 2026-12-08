// Package trash keeps deleted notes and notebooks for 30 days. Deleting is
// moving to the trash and can be undone; Delete forever, Empty trash and the
// purge of items older than 30 days are the only permanent deletions.
package trash

import (
	"encoding/json"
	"errors"
	"fmt"
	"path"
	"time"

	"logbook/internal/notebooks"
	"logbook/internal/notes"
)

// Retention is how long an item stays in the trash before it is deleted
// forever.
const Retention = 30 * 24 * time.Hour

const (
	KindNote     = notes.TrashKindNote
	KindNotebook = notes.TrashKindNotebook
)

// Item is one row of the trash. For a note, Notebook and Section are where it
// was; for a notebook, Notebook is its name. PurgeAt is when it will be
// deleted forever.
type Item struct {
	ID        int64   `json:"id"`
	Kind      string  `json:"kind"`
	Name      string  `json:"name"`
	Notebook  string  `json:"notebook"`
	Section   string  `json:"section"`
	Color     string  `json:"color"`
	NoteCount int     `json:"noteCount"`
	NoteIDs   []int64 `json:"noteIds"`
	TrashedAt string  `json:"trashedAt"`
	PurgeAt   string  `json:"purgeAt"`
}

// Batch is what one delete action put in the trash. Restoring its item ids
// undoes it.
type Batch struct {
	Items []Item `json:"items"`
}

// ItemIDs returns the ids to pass to Restore to undo the batch.
func (b Batch) ItemIDs() []int64 {
	ids := make([]int64, 0, len(b.Items))
	for _, item := range b.Items {
		ids = append(ids, item.ID)
	}
	return ids
}

// Restored says where a restored item went. Renamed is true when a notebook
// came back under a numbered name because its name was taken.
type Restored struct {
	ItemID   int64   `json:"itemId"`
	Kind     string  `json:"kind"`
	Name     string  `json:"name"`
	Notebook string  `json:"notebook"`
	Section  string  `json:"section"`
	NoteIDs  []int64 `json:"noteIds"`
	Renamed  bool    `json:"renamed"`
}

type noteTrash interface {
	Paths() ([]notes.NotePath, error)
	TrashNote(id int64, at time.Time) (notes.TrashItem, error)
	TrashFolder(folder string, name string, metadata string, at time.Time) (notes.TrashItem, error)
	TrashItems() ([]notes.TrashItem, error)
	TrashItem(itemID int64) (notes.TrashItem, error)
	PurgeTrashBefore(cutoff time.Time) (int, error)
	RestoreNote(itemID int64) (notes.Note, error)
	RestoreFolder(itemID int64, folder string) error
	DeleteTrashItem(itemID int64) error
}

type shelf interface {
	Metadata(name string) (notebooks.Metadata, error)
	RestoreMetadata(name string, saved notebooks.Metadata) error
	Forget(name string) error
	AvailableName(name string) (string, error)
}

type Service struct {
	notes     noteTrash
	notebooks shelf
	now       func() time.Time
}

func NewService(noteTrash noteTrash, notebooks shelf) *Service {
	return &Service{notes: noteTrash, notebooks: notebooks, now: time.Now}
}

// TrashNotes moves a selection of notes to the trash as one action, one item
// per note. Every note must be on the shelf; when one fails, the notes
// already trashed come back, so the selection is trashed whole or not at all.
func (s *Service) TrashNotes(noteIDs []int64) (Batch, error) {
	noteIDs = notes.UniqueIDs(noteIDs)
	if err := s.requireOnShelf(noteIDs); err != nil {
		return Batch{}, err
	}
	at := s.now()
	batch := Batch{Items: make([]Item, 0, len(noteIDs))}
	for _, noteID := range noteIDs {
		trashed, err := s.notes.TrashNote(noteID, at)
		if err != nil {
			_, undoErr := s.Restore(batch.ItemIDs())
			return Batch{}, errors.Join(fmt.Errorf("move note %d to the trash: %w", noteID, err), undoErr)
		}
		batch.Items = append(batch.Items, toItem(trashed))
	}
	return batch, nil
}

func (s *Service) requireOnShelf(noteIDs []int64) error {
	paths, err := s.notes.Paths()
	if err != nil {
		return err
	}
	live := make(map[int64]bool, len(paths))
	for _, notePath := range paths {
		live[notePath.ID] = true
	}
	for _, noteID := range noteIDs {
		if !live[noteID] {
			return fmt.Errorf("note %d is not on the shelf", noteID)
		}
	}
	return nil
}

// TrashNotebook moves a notebook, with its sections, notes and every other
// file in its folder, to the trash as one item.
func (s *Service) TrashNotebook(name string) (Item, error) {
	saved, err := s.notebooks.Metadata(name)
	if err != nil {
		return Item{}, err
	}
	encoded, err := json.Marshal(saved)
	if err != nil {
		return Item{}, fmt.Errorf("encode notebook metadata: %w", err)
	}
	trashed, err := s.notes.TrashFolder(name, name, string(encoded), s.now())
	if err != nil {
		return Item{}, err
	}
	if err := s.notebooks.Forget(name); err != nil {
		return toItem(trashed), err
	}
	return toItem(trashed), nil
}

// List returns the trash, the most recently deleted first.
func (s *Service) List() ([]Item, error) {
	trashed, err := s.notes.TrashItems()
	if err != nil {
		return nil, err
	}
	items := make([]Item, 0, len(trashed))
	for _, entry := range trashed {
		items = append(items, toItem(entry))
	}
	return items, nil
}

// Restore brings items back. A note goes back to its notebook and section,
// or to Loose notes when that folder is gone or in the trash. A notebook
// comes back whole, under a numbered name when its name was taken.
func (s *Service) Restore(itemIDs []int64) ([]Restored, error) {
	restored := make([]Restored, 0, len(itemIDs))
	for _, itemID := range itemIDs {
		item, err := s.notes.TrashItem(itemID)
		if err != nil {
			return restored, err
		}
		var result Restored
		if item.Kind == KindNotebook {
			result, err = s.restoreNotebook(item)
		} else {
			result, err = s.restoreNote(item)
		}
		if err != nil {
			return restored, err
		}
		restored = append(restored, result)
	}
	return restored, nil
}

func (s *Service) restoreNote(item notes.TrashItem) (Restored, error) {
	note, err := s.notes.RestoreNote(item.ID)
	if err != nil {
		return Restored{}, err
	}
	notebook, section := notebooks.Placement(note.SourcePath)
	return Restored{ItemID: item.ID, Kind: item.Kind, Name: item.Name, Notebook: notebook, Section: section, NoteIDs: item.NoteIDs}, nil
}

func (s *Service) restoreNotebook(item notes.TrashItem) (Restored, error) {
	name, err := s.notebooks.AvailableName(item.OriginalFolder)
	if err != nil {
		// A folder made outside the app may have a name the app would not
		// accept; it comes back under a plain one.
		if name, err = s.notebooks.AvailableName("Restored notebook"); err != nil {
			return Restored{}, err
		}
	}
	if err := s.notes.RestoreFolder(item.ID, name); err != nil {
		return Restored{}, err
	}
	var saved notebooks.Metadata
	if item.Metadata != "" {
		if err := json.Unmarshal([]byte(item.Metadata), &saved); err != nil {
			saved = notebooks.Metadata{}
		}
	}
	result := Restored{ItemID: item.ID, Kind: item.Kind, Name: item.Name, Notebook: name, NoteIDs: item.NoteIDs, Renamed: name != item.OriginalFolder}
	return result, s.notebooks.RestoreMetadata(name, saved)
}

// DeleteForever deletes items permanently, with their notes and files.
func (s *Service) DeleteForever(itemIDs []int64) (int, error) {
	deleted := 0
	for _, itemID := range itemIDs {
		if err := s.notes.DeleteTrashItem(itemID); err != nil {
			return deleted, err
		}
		deleted++
	}
	return deleted, nil
}

// Empty deletes everything in the trash permanently.
func (s *Service) Empty() (int, error) {
	items, err := s.notes.TrashItems()
	if err != nil {
		return 0, err
	}
	ids := make([]int64, 0, len(items))
	for _, item := range items {
		ids = append(ids, item.ID)
	}
	return s.DeleteForever(ids)
}

// PurgeExpired deletes forever the items that have been in the trash longer
// than Retention, all in the workspace that was open when it started: it may
// run in the background while the user opens another workspace.
func (s *Service) PurgeExpired() (int, error) {
	return s.notes.PurgeTrashBefore(s.now().Add(-Retention))
}

func toItem(trashed notes.TrashItem) Item {
	item := Item{
		ID:        trashed.ID,
		Kind:      trashed.Kind,
		Name:      trashed.Name,
		NoteCount: trashed.NoteCount,
		NoteIDs:   append([]int64{}, trashed.NoteIDs...),
		TrashedAt: trashed.TrashedAt,
	}
	if at, err := time.Parse(time.RFC3339, trashed.TrashedAt); err == nil {
		item.PurgeAt = at.Add(Retention).UTC().Format(time.RFC3339)
	}
	if trashed.Kind == KindNotebook {
		item.Notebook = trashed.OriginalFolder
		var saved notebooks.Metadata
		if json.Unmarshal([]byte(trashed.Metadata), &saved) == nil {
			item.Color = saved.Color
		}
		return item
	}
	if trashed.OriginalFolder != "" {
		item.Notebook, item.Section = notebooks.Placement(path.Join(trashed.OriginalFolder, "note.md"))
	}
	return item
}
