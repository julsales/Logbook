# 0052. Deleted notebooks and notes go to a trash for 30 days

- Status: Accepted
- Date: 2026-12-06

## Context

[0048](0048-a-notebook-is-a-folder.md) made deleting a notebook move its notes to Loose notes, and deleting a note removed it at once. Julia decided that deleting should work the way Google Drive does: the notebook takes its notes with it into a trash, and a deleted note goes there too. The case study she asked to follow, from the Google Drive Help pages, says:

1. Deleting a folder moves it, with everything inside, to the Trash as one item; nothing is deleted right away.
2. Moving to the Trash asks for no confirmation; a message offers Undo instead. Moving or deleting a multi-selection is one action with one Undo.
3. The Trash lists each item with Restore and Delete forever; Delete forever and Empty trash ask for confirmation because they cannot be undone.
4. Items are deleted automatically after 30 days in the Trash, and trashed items appear in no search, list or folder.
5. Restore puts an item back in its original folder; when that folder is gone or also in the Trash, the item goes to the root (My Drive).

Sources: [Delete and restore files](https://support.google.com/drive/answer/2375102), [Recover a deleted file](https://support.google.com/drive/answer/1716222), [Organize your files](https://support.google.com/drive/answer/2375091).

## Decision

- This replaces the notebook-deletion rule of [0048](0048-a-notebook-is-a-folder.md); the rest of 0048 stays in force.
- Deleting a notebook moves it, with its sections, its notes and every other file in its folder, to the trash as **one item**. It is restored whole, never note by note.
- Deleting a note, or a selection of notes, moves each note to the trash as its own item, in one action.
- Moving to the trash needs no confirmation, because it can be undone: the action returns the trash items, and restoring them puts everything back where it was. Moving a selection of notes to another notebook is also one action, and returns what undoes it.
- A trashed item keeps its notes' rows in SQLite with their flashcards, summaries and quizzes; its Markdown files move into the hidden `.trash/<item>/` folder of the workspace's Markdown folder, never removed until the item is deleted forever. Trashed notes are left out of the note lists, the shelf, search, the general chat's retrieval, review and notebook exports.
- The trash lists each item with the date it was deleted and the date it will be deleted forever, 30 days later.
- Restoring a note puts it back in its notebook and section. When that folder is gone, renamed or in the trash, the note goes to Loose notes; a file already at the destination is never replaced. Restoring a notebook whose name is now taken brings it back with a number (`Biology 2`), as 0048 does for new notebooks, with its colour and favourite.
- Delete forever (one item) and Empty trash are permanent and are confirmed by the interface. Items older than 30 days are deleted forever in the background when a workspace opens, without holding up the interface.

## Consequences

- A notebook folder with files that are not notes no longer stays behind after a delete: the whole folder goes to the trash, so nothing the user put there is lost or left orphaned.
- A note restored after its notebook was deleted lands in Loose notes, not in a recreated notebook; restoring the notebook first and then the note puts it back in place.
- Until an item is deleted forever, its files still take space in the workspace.
