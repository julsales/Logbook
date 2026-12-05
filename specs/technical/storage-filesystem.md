# Technical Contract — Storage and Filesystem

## Split authority

- Markdown files are authoritative for user-authored note bodies.
- SQLite is authoritative for app-managed state: IDs, metadata, tags, imports, flashcards, review/FSRS data, quizzes, AI caches, source manifests, chunks/embeddings, chat history/citations, and settings.
- DB/WAL/SHM live in user-scoped app data.
- Reconcile mismatches instead of silently deleting or overwriting data.
- Missing/unsafe files become recoverable states; destructive cleanup requires explicit user intent.
- Notebooks and sections are the folders of the Markdown folder ([0048](../../docs/decisions/0048-a-notebook-is-a-folder.md)); the `notebooks` table holds only colour and favourite, keyed by folder name. `internal/notebooks` owns the names and the shelf, `internal/notes` owns every move of a note file or folder.

## SQLite

- Never rewrite a migration that may have shipped; add a new ordered migration.
- CGO lanes may use `go-sqlite3`; `CGO_ENABLED=0` remains supported via `modernc.org/sqlite`.

## File safety

- Normal import/export uses native file/folder pickers.
- Treat user paths, Markdown, PDFs, imports, and supplemental documents as untrusted.
- Canonicalize paths and reject traversal, symlink/reparse escapes, sibling-prefix mistakes, and unsafe replacements.
- Moving a note, renaming a notebook folder, deleting a notebook and exporting one never replace or delete a file: a taken name gets a number, and only empty folders are removed.
- Use atomic publication helpers so failed writes preserve the previous content.
- Obsidian sources remain import-only unless current product context explicitly changes that contract.
- External Markdown edits reconcile metadata and invalidate stale derived AI/retrieval data.
- Edit conflicts preserve displaced content in a recovery snapshot and notify the user.
