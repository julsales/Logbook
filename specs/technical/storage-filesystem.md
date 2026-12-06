# Technical Contract — Storage and Filesystem

## Split authority

- Markdown files are authoritative for user-authored note bodies.
- SQLite is authoritative for app-managed state: IDs, metadata, tags, imports, flashcards, review/FSRS data, quizzes, AI caches, source manifests, chunks/embeddings, chat history/citations, and settings.
- DB/WAL/SHM live in user-scoped app data.
- Reconcile mismatches instead of silently deleting or overwriting data.
- Missing/unsafe files become recoverable states; destructive cleanup requires explicit user intent.
- Notebooks and sections are the folders of the Markdown folder ([0048](../../docs/decisions/0048-a-notebook-is-a-folder.md)); the `notebooks` table holds only colour and favourite, keyed by folder name. `internal/notebooks` owns the names and the shelf, `internal/notes` owns every move of a note file or folder.
- The trash ([0054](../../docs/decisions/0054-deleted-notebooks-and-notes-go-to-a-trash-for-30-days.md)): `trash_items` holds one row per deleted note or notebook (kind, name, original folder, notebook colour/favourite, deleted date) and `notes.trash_item_id` ties each trashed note to its item; trashed notes keep their rows and study data. Their files live in `.trash/<item id>/` of the Markdown folder, which, like `.logbook`, is never a notebook, never watched and never scanned for orphans. Queries for lists, the shelf, retrieval and review leave out notes with a `trash_item_id`. `internal/notes` moves the files, `internal/trash` owns the rules (one item per notebook, restore placement, 30-day purge).

## SQLite

- Never rewrite a migration that may have shipped; add a new ordered migration.
- CGO lanes may use `go-sqlite3`; `CGO_ENABLED=0` remains supported via `modernc.org/sqlite`.

## File safety

- Normal import/export uses native file/folder pickers.
- Treat user paths, Markdown, PDFs, imports, and supplemental documents as untrusted.
- Canonicalize paths and reject traversal, symlink/reparse escapes, sibling-prefix mistakes, and unsafe replacements.
- Moving a note, renaming a notebook folder, moving a note or notebook to the trash, restoring it and exporting a notebook never replace or delete a file: a taken name gets a number, and only empty folders are removed. Only Delete forever, Empty trash and the 30-day purge delete files, and only inside a trash item's folder; a symlink there is removed as a link, never followed.
- Use atomic publication helpers so failed writes preserve the previous content.
- Obsidian sources remain import-only unless current product context explicitly changes that contract.
- External Markdown edits reconcile metadata and invalidate stale derived AI/retrieval data.
- Edit conflicts preserve displaced content in a recovery snapshot and notify the user.
