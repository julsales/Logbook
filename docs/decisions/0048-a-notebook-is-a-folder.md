# 0048. A notebook is a folder

- Status: Accepted
- Date: 2026-12-05

## Context

Notes were one flat list, told apart only by tags and by where they were imported from. The interface redesign groups them into notebooks, and Julia decided what a notebook is: a folder of the workspace's Markdown folder, so the grouping is visible outside the app and survives without the database ([0001](0001-data-ownership-and-recovery.md)). The designer's notes on the Notebooks, Import and Today boards of the wireframe carry the rules below.

## Decision

- A notebook is a top-level folder of the workspace's Markdown folder. A folder directly inside it is a section. A note deeper than that belongs to the section of its first folder.
- Notes outside any folder are **Loose notes**. Loose notes is always on the shelf and is not a folder: it cannot be renamed or deleted.
- Folders whose name starts with a dot, among them `.logbook`, are app data and never notebooks. `imports/` held imported notes before notebooks existed; the notes still in it are loose notes, and `imports` cannot be a notebook name.
- Creating a notebook creates an empty folder. It asks only for a name and one of six colours, in three complementary pairs: petrol and coral, plum and moss, kraft and slate. Loose notes is neutral.
- A repeated name never merges into the existing notebook: the new one gets a number (`Biology 2`), and the confirmation says so before it happens. Names are compared without letter case.
- The folders are the source of truth for which notebooks and sections exist. SQLite stores only what a folder cannot say: the colour, whether the notebook is a favourite, and when it was marked. A folder made outside the app is a notebook with a default colour.
- Favourites come first, then the other notebooks by name, then Loose notes. Today shows up to four notebooks in that order and a fifth button, All notebooks.
- Importing a folder or an Obsidian vault creates notebooks, never loose files in a hidden import folder: either one notebook whose subfolders are sections, or one notebook per subfolder with the notes at the top going to Loose notes. Importing the same folder again follows the repeated-name rule. Stopping an import keeps the notes already imported.
- Moving a note into a notebook or section moves its Markdown file. A file already at the destination is never replaced: the moved file gets a numbered name.
- Renaming a notebook renames its folder and refuses a name that is taken.
- Deleting a notebook happens only after a confirmation and deletes nothing the user wrote: its notes become loose notes, and the folder is removed only when nothing else is left in it. A folder that still holds other files stays, and the interface says so.
- Exporting a notebook copies its notes into a new folder with the sections as subfolders, and never writes into an existing folder.
- Notebook and section names are single folder names: no path separators, no leading dot, no reserved device names, at most 80 characters. Paths that leave the Markdown folder, through traversal or a symlink, are rejected.

## Consequences

- Reorganising folders in a file manager reorganises the notebooks; the colour and favourite of a folder renamed outside the app are lost, because they are keyed by folder name.
- Notes imported before this decision stay where they are, under `imports/`, and show as loose notes until the person moves them.
- A notebook cannot be empty of a folder: there is no notebook that exists only in the database.
- Flashcards tied to a section and a review limited to one notebook build on this structure and are separate decisions.
