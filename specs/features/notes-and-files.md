# Feature Contract — Notes and Files

## Workspaces and notes

- Users can create/open local workspaces and create, edit, save, recover, and delete notes; deleted notes and notebooks go to a trash for 30 days.
- Note bodies remain editable Markdown files; app-managed metadata/state lives in SQLite.
- Tags and source metadata organize notes without replacing Markdown ownership.
- External file changes are reconciled without silently discarding user content.
- The app opens on Today: the last note to keep writing, the cards due, up to four notebooks, and the four most recent notes. With no notes and no notebooks it asks what to study and offers New note and Import. Closing the last note, or deleting the open note, goes back to Today.
- A note opens on four views under the title bar: Note, Summaries, Flashcards and Quiz. The Note view is a ruled sheet with the path to the note above it (notebook, section, note), the creation date in the margin, the title, the tags and the text. Move to notebook, Share or export and Delete note are in a three-dot menu; delete asks first. Selecting text shows three icon buttons over it: summarize the selection, generate flashcards from it, and ask about it, each opening the AI panel.
- The Note view renders Markdown as it is typed: headings, lists, tasks, quotes, callouts, rules, code, bold, italic, strikethrough, `==highlight==`, links and wikilinks. Only the line being written shows its Markdown marks, and only while the editor has the focus: a note that was just opened is fully rendered, and a press anywhere outside the text (the empty sheet, the margins, the rest of the window) leaves the line and renders it. A view that was opened stays built while another one shows, so changing view loses nothing.
- The notes drawer opens from the Notes icon, over the current screen, and closes when a note is picked or created, moving focus into the editor. It shows the notebooks as a tree that opens and closes, with their sections and no counters, a search field, and the source filter behind an icon. The screen under it cannot be reached while it is open.

## Notebooks

The decision is [0048](../../docs/decisions/0048-a-notebook-is-a-folder.md).

- A notebook is a top-level folder of the workspace's Markdown folder; a folder inside it is a section; notes outside any folder are Loose notes, which is always present and cannot be renamed or deleted.
- A notebook has a name and one of six colours (petrol, coral, plum, moss, kraft, slate). Creating one creates an empty folder. A repeated name becomes a numbered one (`Biology 2`) and the dialog says so first.
- A notebook, and Loose notes, can be marked as a favourite. The shelf lists favourites first, then the others by name, then Loose notes. Today shows up to four notebooks in that order and an All notebooks button.
- One notebook lists its notes with section tabs that filter them, creates a note in the open notebook or section, adds a section, and offers Rename, Export and Delete in a menu.
- A note can be moved to another notebook or section, or to Loose notes, from a dialog that picks both; pending edits are saved first, and its Markdown file moves with it and never replaces a file already there.
- Several notes can be moved to a notebook or section at once, as one action that can be undone; undoing puts each note back where it was, or in Loose notes when that notebook or section is gone.

## Trash

The decision is [0056](../../docs/decisions/0056-deleted-notebooks-and-notes-go-to-a-trash-for-30-days.md).

- Deleting a notebook moves it, with its sections, notes and other files, to the trash as one item; deleting a note or a selection of notes moves each note there, in one action. Both can be undone and need no confirmation.
- Trashed notes are not in the note lists, the shelf, search, the general chat, review or notebook exports. Their flashcards, summaries and quizzes come back with them.
- The trash lists each item with the date it was deleted and the date it will be deleted forever (30 days later), with Restore and Delete forever, and an Empty trash action; the permanent ones ask first.
- Restoring a note puts it back in its notebook and section, or in Loose notes when that folder is gone or in the trash. Restoring a notebook brings it back whole with its colour and favourite, under a numbered name when its name is taken.
- Items older than 30 days are deleted forever in the background when a workspace opens.
- In the interface a delete or a move shows a toast with Undo instead of asking first. Trash is a screen of the rail. Every note row (a notebook's notes, Loose notes, the Notes drawer, Today's recent notes) has a three-dot menu with Move to… and Delete; the lists of a notebook, Loose notes and the drawer also select several notes (checkbox, Shift for a range, Select all, Esc to clear) and move or delete them as one action with one Undo. Move to… picks from the notebook › section tree and can create a notebook there.
- Colour and favourite are app metadata in SQLite, keyed by folder name. Everything else comes from the folders.

## Import

- Import is one dialog from start to end: the source, the system picker, a confirmation, progress, and the result.
- Obsidian/Markdown folders use a native folder picker and are import-only; Logbook does not write back to the source vault. The folder is counted first, then imported as notebooks: one notebook per subfolder (notes at the top go to Loose notes) or the whole folder as one notebook whose subfolders are sections. It never merges into an existing notebook.
- A folder import runs in the background. The Import button of the rail carries a badge while it runs and after it ends, until the result is opened. Stopping keeps the notes already imported. Files that are not notes, or cannot be read, are skipped and listed in the result. Hidden files and folders are ignored.
- TXT/Markdown files use a native file picker and become editable notes, in the notebook chosen in the confirmation.
- Selectable-text PDFs are supported: the confirmation says how many pages have text and which notebook the note goes to. Image-only PDFs require future OCR support.
- Imported files/content are untrusted input and must pass path/content safety checks.
- First-run import may create or restore the default workspace.
- The first launch ever shows a welcome and a setup (workspace, notes, local AI, appearance); it never shows again, and later changes live in Settings ([0047](../../docs/decisions/0047-first-run-setup-shows-once.md)). With no workspace open after that, a small dialog offers to create or open one.
- The interface is in English and Brazilian Portuguese. The language is Auto (the system language, falling back to English), English or Português (Brasil), chosen in the setup and in Settings under Personalization, and it applies at once. It is separate from the AI output language, and it does not translate notes, model descriptions or errors written by the Go side ([0054](../../docs/decisions/0054-the-interface-is-in-english-and-brazilian-portuguese.md)).
- Note text has three sizes, Small, Medium (default) and Large, chosen in the setup's Appearance step (with a live sample of note text) and in Settings under Personalization, and saved per installation. It applies to the note sheet and to summary sheets; the rules of the sheet stay 36px apart ([0050](../../docs/decisions/0050-note-text-size-is-a-saved-preference.md)).
- A long note title wraps on the sheet instead of being cut off; the title grows in whole rules, so the text under it stays on the rules. Enter does not add a line to a title.
- While the notes, the notebooks, a note, its summary or its flashcards are being read, the screen shows text-shaped placeholder bars where the text will be, never the empty-state message; a screen reader hears what is loading once.

## Export

- Portable text/Markdown-oriented exports remain available for user-owned data.
- A notebook exports as a folder of Markdown files with its sections as subfolders, into a new folder that never overwrites an existing one.
- PDF export produces readable/shareable output without changing Markdown authority.
- Anki-compatible export includes real `.apkg` generation; compatibility paths may remain where useful.

## Recovery invariant

Failed writes, reconciliation, imports, exports, and workspace transitions must preserve existing user content/history whenever recovery is possible. Edit conflicts use last-write-wins with a user-visible recovery snapshot of displaced content.
