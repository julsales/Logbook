package main

import (
	"logbook/internal/trash"
)

// Trash: deleted notes and notebooks stay in the trash for 30 days. Moving
// to the trash needs no confirmation because it can be undone with
// RestoreFromTrash; Delete forever and Empty trash are permanent.

// TrashNotes moves a selection of notes (or one) to the trash as one action.
// Passing the batch's item ids to RestoreFromTrash undoes it.
func (a *App) TrashNotes(noteIDs []int64) (trash.Batch, error) {
	return a.trash.TrashNotes(noteIDs)
}

// TrashNotebook moves a notebook with its sections and notes to the trash as
// one item.
func (a *App) TrashNotebook(name string) (trash.Item, error) {
	return a.trash.TrashNotebook(name)
}

// ListTrash lists the trash, the most recently deleted first, with the date
// each item was deleted and the date it will be deleted forever.
func (a *App) ListTrash() ([]trash.Item, error) {
	return a.trash.List()
}

// RestoreFromTrash brings items back where they were. A note whose notebook
// or section is gone or in the trash goes to Loose notes; a notebook whose
// name is taken comes back with a number.
func (a *App) RestoreFromTrash(itemIDs []int64) ([]trash.Restored, error) {
	return a.trash.Restore(itemIDs)
}

// DeleteFromTrashForever permanently deletes items after the interface
// confirmed it.
func (a *App) DeleteFromTrashForever(itemIDs []int64) (int, error) {
	return a.trash.DeleteForever(itemIDs)
}

// EmptyTrash permanently deletes everything in the trash after the interface
// confirmed it.
func (a *App) EmptyTrash() (int, error) {
	return a.trash.Empty()
}

// purgeTrashInBackground deletes forever the items older than 30 days without
// holding up the workspace opening.
func (a *App) purgeTrashInBackground() {
	if a.trash == nil {
		return
	}
	go func() {
		purged, err := a.trash.PurgeExpired()
		if err != nil {
			a.logger.Warn("purge expired trash", "error", err.Error())
			return
		}
		if purged > 0 {
			a.logger.Info("purged expired trash", "items", purged)
		}
	}()
}
