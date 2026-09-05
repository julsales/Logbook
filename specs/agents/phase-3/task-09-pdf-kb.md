# Phase 3 Task 09 — PDF knowledge-base import

## Goal

Import PDFs as AI-consumable reference documents stored outside the editable note list (`ai_source_documents` + app-managed files). Not Phase 5 general RAG chat.

## Behavior

- Native file picker later; this task may accept an already-picked path through a service method (tests use temp files).
- Wails `ImportSourceDocument(path)` is gated: only PDFs approved by `PickPDFImportFile` / `StartSourceDocumentImport` / `StartImport("pdf")` are accepted. Approval captures the file's identity, size and modification time when the picker returns; replacing or modifying it requires selecting it again. Frontend should prefer `StartSourceDocumentImport()` so JS never supplies a raw path.
- Size-cap imported PDFs (32MiB file, 200 pages, 8MiB page content). pdfcpu parse reads through `io.LimitReader`.
- Copy into app-managed storage; store `rel_path`, `title`, `content_hash`.
- Read through a no-follow file handle, compare the opened identity with picker approval, and check metadata again after the bounded read. Hash, extraction and managed PDF publication use the same in-memory snapshot, never separate opens of the selected path.
- Each attempt owns a private `kb/pdf/<hash>/import-*/` directory. Failure removes that attempt's PDF and sidecar and rolls back its database transaction. Old unreferenced files do not block retries and are not overwritten or deleted. A completed import with the same hash and filename remains a duplicate, including rows using the previous storage layout.
- The coordinator in `internal/app` owns workspace setup, native picker interaction, approval, operation registration and progress. Wails bindings only forward calls. Workspace cancellation is passed to the import service and checked before publication/commit; PDF parsing itself is synchronous and is not forcibly interrupted.
- Extract text for later AI context (reuse ingest/pdf where possible).
- Do not create `notes` rows.
- Path safety: reject traversal/symlink escape.
- Logs omit file contents.

## Tests first

1. Import creates ai_source_documents row, notes count unchanged.
2. Traversal path rejected.
3. Duplicate rel_path unique index.
4. Extracted text available to a getter used by later Complete() calls.
5. Retry after sidecar failure (before and after publication) and database failure; preserve preexisting files.
6. Reject replacement after picker approval; retain agreement between hash, sidecar and managed PDF when the original pathname changes during extraction.
7. Accept page content through 8MiB inclusive and reject 8MiB + 1 byte.
8. Test the coordinator's picker cancellation, setup/import errors, progress and workspace cancellation without native dialogs; operation events omit raw import errors.
