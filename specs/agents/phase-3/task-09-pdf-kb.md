# Phase 3 Task 09 — PDF knowledge-base import

## Goal

Import PDFs as AI-consumable reference documents stored outside the editable note list (`ai_source_documents` + app-managed files). Not Phase 5 general RAG chat.

## Behavior

- Native file picker later; this task may accept an already-picked path through a service method (tests use temp files).
- Wails `ImportSourceDocument(path)` is gated: only paths remembered from `PickPDFImportFile` / `StartSourceDocumentImport` / `StartImport("pdf")` are accepted. Frontend should prefer `StartSourceDocumentImport()` so JS never supplies a raw path.
- Size-cap imported PDFs (32MiB file, 200 pages, 8MiB page content). pdfcpu parse reads through `io.LimitReader`.
- Copy into app-managed storage; store `rel_path`, `title`, `content_hash`.
- Extract text for later AI context (reuse ingest/pdf where possible).
- Do not create `notes` rows.
- Path safety: reject traversal/symlink escape.
- Logs omit file contents.

## Tests first

1. Import creates ai_source_documents row, notes count unchanged.
2. Traversal path rejected.
3. Duplicate rel_path unique index.
4. Extracted text available to a getter used by later Complete() calls.
