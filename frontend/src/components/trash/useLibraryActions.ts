import {useRef} from 'react';
import {
  MoveNotesToNotebook,
  RestoreFromTrash,
  TrashNotebook,
  TrashNotes,
  UndoMoveNotes,
} from '../../../wailsjs/go/main/App';
import {errorMessage} from '../../lib/errors';
import type {Notebook} from '../../lib/notebooks';
import {normalizeRestored, normalizeTrashItem, placeLabel, restoredLabel, trashedNotesLabel} from '../../lib/trash';

type LibraryActionsOptions = {
  /** Shows the toast, with an action when the change can be undone. */
  notify: (text: string, action?: {label: string; run: () => void}) => void;
  onError: (message: string) => void;
  /** Reads the notes and the shelf again. */
  refresh: () => Promise<void>;
  /** Saves the pending edits of these notes, so the file that moves is the latest. */
  flush: (noteIds: number[]) => Promise<void>;
  /** These notes left the library: their tabs close. */
  onTrashed: (noteIds: number[]) => void;
  /** The files of these notes changed place. */
  onMoved: (noteIds: number[]) => Promise<void> | void;
};

export type LibraryActions = {
  /** Moves notes to the trash as one action, with one Undo. */
  trashNotes: (noteIds: number[]) => Promise<void>;
  /** Moves a notebook with everything in it to the trash; resolves to whether it worked. */
  trashNotebook: (notebook: Notebook) => Promise<boolean>;
  /** Moves notes as one action, with one Undo. Resolves to an error message when it fails. */
  moveNotes: (noteIds: number[], notebook: string, section: string) => Promise<string | void>;
};

/**
 * Delete and move as Google Drive does them: nothing asks first, the change
 * happens, and a toast offers Undo.
 */
export function useLibraryActions(options: LibraryActionsOptions): LibraryActions {
  const latest = useRef(options);
  latest.current = options;

  async function undoTrash(itemIds: number[]) {
    const {notify, onError, refresh} = latest.current;
    try {
      const restored = ((await RestoreFromTrash(itemIds)) ?? []).map(normalizeRestored);
      await refresh();
      notify(restoredLabel(restored));
    } catch (err) {
      await refresh();
      onError(errorMessage(err, 'Could not undo the delete. Look for it in the trash.'));
    }
  }

  async function trashNotes(noteIds: number[]) {
    if (noteIds.length === 0) return;
    const {notify, onError, refresh, flush, onTrashed} = latest.current;
    // A note that cannot be saved can still be deleted.
    await flush(noteIds).catch(() => undefined);
    try {
      const batch = await TrashNotes(noteIds);
      const itemIds = (batch?.items ?? []).map((item) => normalizeTrashItem(item).id);
      onTrashed(noteIds);
      await refresh();
      notify(trashedNotesLabel(noteIds.length), {label: 'Undo', run: () => void undoTrash(itemIds)});
    } catch (err) {
      await refresh();
      onError(errorMessage(err, noteIds.length === 1 ? 'Could not delete the note.' : 'Could not delete the notes.'));
    }
  }

  async function trashNotebook(notebook: Notebook): Promise<boolean> {
    const {notify, onError, refresh, flush, onTrashed} = latest.current;
    const noteIds = [...notebook.noteIds, ...notebook.sections.flatMap((section) => section.noteIds)];
    await flush(noteIds).catch(() => undefined);
    try {
      const item = normalizeTrashItem(await TrashNotebook(notebook.name));
      onTrashed(noteIds);
      await refresh();
      notify('Notebook moved to trash', {label: 'Undo', run: () => void undoTrash([item.id])});
      return true;
    } catch (err) {
      await refresh();
      onError(errorMessage(err, 'Could not delete the notebook.'));
      return false;
    }
  }

  async function moveNotes(noteIds: number[], notebook: string, section: string): Promise<string | void> {
    if (noteIds.length === 0) return;
    const {notify, onError, refresh, flush, onMoved} = latest.current;
    try {
      await flush(noteIds);
      const batch = await MoveNotesToNotebook(noteIds, notebook, section);
      await onMoved(noteIds);
      await refresh();
      notify(`Moved to ${placeLabel(notebook, section)}`, {
        label: 'Undo',
        run: () => {
          void (async () => {
            try {
              await UndoMoveNotes(batch);
              await latest.current.onMoved(noteIds);
              await refresh();
              notify('Move undone');
            } catch (err) {
              await refresh();
              onError(errorMessage(err, 'Could not undo the move.'));
            }
          })();
        },
      });
    } catch (err) {
      return errorMessage(err, noteIds.length === 1 ? 'Could not move the note.' : 'Could not move the notes.');
    }
  }

  return {trashNotes, trashNotebook, moveNotes};
}
