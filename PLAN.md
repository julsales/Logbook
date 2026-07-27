# Phase 1 Hardening Plan

## Decisions

- PDF import and PDF export are Phase 1 scope. OCR remains deferred.
- Markdown files are authoritative for note body content; SQLite is authoritative for app-managed state.
- Edit conflicts use last-write-wins with user notification and a recovery snapshot of the displaced file content.
- First-run import automatically creates or restores the default workspace.

## Delivery Rules

- Implement each section as a separate, reviewable change.
- Follow strict RED-GREEN-REFACTOR for every non-trivial behavior.
- Keep `app.go` limited to lifecycle hooks and one-line forwarding methods.
- Do not mix Phase 2 features into this hardening work.
- Never silently delete or overwrite Markdown content, SQLite study state, or a conflicting draft.

## 1. Safe File Operations

Close the path-escape and truncation risks before exposing imports more broadly.

### Changes

- Add a failing test for a symlink followed by multiple nonexistent descendants.
- Replace string-prefix containment with canonical-root validation using the deepest existing ancestor and `filepath.Rel`.
- Revalidate the destination parent after creating missing directories and before writing.
- Add a same-directory atomic replacement helper under `internal/platform/`.
- Route note creation, note updates, imports, and exports through the atomic helper.
- Remove the duplicate `osWriteFile` implementation from `internal/notes/service.go`.
- Ensure failed writes leave the original file unchanged and remove temporary files.

### Tests

- Reject traversal and absolute paths.
- Reject existing file and directory symlink escapes.
- Reject a symlink followed by missing descendants.
- Reject sibling-prefix paths such as `files-other` for a `files` root.
- Preserve the old file when writing, syncing, closing, or replacement fails.
- Verify destination replacement on Windows as part of the Windows validation lane.

## 2. Versioned SQLite Foundation

Replace the ad hoc migration behavior before adding reconciliation state.

### Changes

- Use ordered migrations tracked through SQLite `user_version`.
- Baseline existing Phase 1 databases without losing notes, tags, imports, exports, or review state.
- Add `notes.file_status`, `notes.content_hash`, and `notes.last_reconciled_at`.
- Run `PRAGMA quick_check` before modifying an existing database.
- Reject corrupt and newer-than-supported databases with typed errors.
- Use `SetMaxOpenConns(1)` so connection-local pragmas remain deterministic.
- Verify and retain foreign keys, WAL mode, and `cache_size=10000`.
- Harden the database directory and database file before migration writes.
- Harden WAL and SHM files when SQLite creates them instead of pre-creating empty sidecars.

### Tests

- Create the complete schema from a blank database.
- Upgrade a legacy Phase 1 database and preserve existing data.
- Reject a corrupt database before migration or writes.
- Reject an unsupported future schema version.
- Verify foreign keys, WAL, and cache settings on the active connection.

The single SQLite connection is intentional for Phase 1. Parallel connections should be introduced only if profiling demonstrates a need.

## 3. Recoverable Note Mutations

Define explicit behavior for operations spanning Markdown and SQLite. The two stores cannot share one atomic transaction, so every partial failure must remain recoverable.

### Changes

- Create notes in a database transaction, write Markdown atomically, and commit only after the file succeeds.
- Keep a recoverable file backup until a note update commits to SQLite.
- Stage deleted Markdown in a workspace-local trash directory before deleting SQLite state.
- Restore the staged file when the database transaction fails.
- Purge staged files only after the database deletion commits.
- Preserve tags, review items, and review logs whenever an operation fails.
- Detect and surface unindexed or orphaned Markdown instead of deleting it automatically.
- Return an actionable recovery error when compensation also fails.

### Tests

- A file failure leaves no committed note row.
- A database update failure preserves the previous Markdown and SQLite body.
- A database delete failure restores the file and preserves tags and review state.
- Startup recovers an interrupted staged deletion.
- Import collisions never overwrite an unindexed Markdown file.

## 4. Reconciliation and Edit Conflicts

Make Markdown authority explicit. When an app save races with an external edit, the latest app draft wins, the displaced external content remains recoverable, and the user is notified.

### Backend Changes

- Add `contentHash` and `fileStatus` to note and summary contracts.
- Replace `UpdateNote(id, title, body)` with a request containing `expectedContentHash`.
- Hash the current Markdown file immediately before saving.
- When the expected hash is stale, save the current file content to a workspace-local recovery snapshot before applying the latest draft.
- Return structured `saved`, `conflict_resolved`, or `missing` results rather than relying on generic errors.
- Persist `ok`, `missing`, `unreadable`, and `unsafe_path` file states; report resolved save conflicts through the save result and recovery snapshot.
- Return cached SQLite content for a missing note instead of failing to open it.
- Refresh the SQLite body, preview, hash, and derived metadata after an external edit.
- Preserve tags and all review state during reconciliation.

### Frontend Changes

- Allow only one save request in flight for the selected note.
- Queue only the latest draft while a save is running.
- Ignore completions from an older note or save generation.
- Preserve the local draft until the save result is applied.
- Notify the user when last-write-wins displaced an external edit and make the recovery snapshot available.
- Stop autosave while a note is missing or unreadable.

### Tests

- A stale content hash creates a recovery snapshot, saves the latest draft, and returns `conflict_resolved`.
- Detect an external edit made after the note was opened.
- Serialize two saves based on one hash so the latest queued draft wins.
- Ensure a stale save completion cannot replace newer editor text.
- Preserve the displaced external version in the recovery snapshot.
- Preserve tags and review state after reconciliation.

## 5. Recovery and File Watching

Complete the reconciliation lifecycle required by Phase 1.

### Changes

- Run asynchronous reconciliation after workspace activation and after imports.
- Add `fsnotify` for incremental changes with a lightweight periodic fallback.
- Debounce file events by workspace-relative path.
- Add watches for newly created directories.
- Persist missing and unreadable states across restarts.
- Add `Restore cached copy`, `Locate replacement`, and `Remove from workspace` actions.
- Copy a selected replacement into managed workspace storage instead of binding to an arbitrary external path.
- Surface unindexed Markdown as recoverable content.
- Emit sanitized reconciliation events without absolute paths or note content.
- Stop and await the watcher before workspace replacement or shutdown.

### Tests

- Reconcile an external edit and refresh the note summary.
- Persist a missing state across restart.
- Restore a missing file from the cached SQLite body.
- Relink through a native picker and reject unsafe replacement paths.
- Ensure a watcher never writes to the imported source vault.
- Ensure workspace shutdown stops all watcher activity before closing SQLite.

## 6. Workspace-Bound Import and Export Jobs

Fix workspace races and keep native pickers as the filesystem security boundary.

### Backend Changes

- Move goroutine and event orchestration from `app.go` into a focused `internal/app/operations.go` coordinator.
- Capture one workspace, database, and files directory when a job starts.
- Give every operation a context, job ID, progress state, and one terminal result.
- Cancel and await active jobs before closing or replacing a workspace.
- Replace path-taking Wails bindings with picker-owning methods such as `StartImport(kind)` and `StartExport(noteID, kind)`.
- Keep raw-path methods internal for service and integration tests.
- Automatically create or restore the default workspace before first-run import.
- Make reimports update changed source content rather than returning stale notes.
- Namespace imported vault paths so separate vaults cannot collide on the same relative path.
- Avoid emitting or logging absolute source paths.

### Frontend Changes

- Wire the sidebar Imports button to an import dialog.
- Keep import available as a first-run onboarding action.
- Subscribe to operation events before starting work.
- Track progress and terminal results by job ID.
- Ignore stale events from an old workspace or completed job.
- Keep success and failure visible until dismissed.
- Expose cancellation only after backend cancellation is real.

### Event Contract

Every event includes:

- Job ID.
- Workspace ID.
- Operation and format kind.
- Current and total item counts.
- A safe basename or vault-relative display label.
- A terminal success, canceled, or error result.

### Tests

- Switching workspace during import cancels the job and never writes to the new workspace.
- Shutdown waits for active jobs before closing SQLite.
- Every job emits exactly one terminal event.
- Picker cancellation is a neutral result.
- Raw paths are not accepted from frontend bindings.
- Changed source files update the imported note.
- Separate vaults with the same relative path do not collide.

## 7. Export Correctness and PDF Support

Finish the supported formats without claiming unsupported behavior.

### Changes

- Convert Markdown to readable plain text for TXT export.
- Preserve link labels, code contents, paragraph boundaries, and list text while removing Markdown markers where reasonable.
- Replace synthetic Anki cards with one honest title/body TSV note.
- Escape tabs and convert internal line breaks so each Anki record remains valid.
- Label the format `Anki TSV (.tsv)`.
- Write every export atomically through the backend-owned native picker.
- Report export progress, success, warning, cancellation, and failure in the UI.
- Treat a completed file with failed history bookkeeping as success with a warning.
- Import selectable-text PDFs through the backend-owned native picker and pdfcpu.
- Copy imported PDFs into managed workspace storage and store extracted text as editable Markdown with source metadata.
- Report image-only PDFs as unsupported without OCR; do not silently import empty content.
- Export notes to a readable PDF artifact while keeping Markdown authoritative.
- Keep OCR explicitly deferred.

### Tests

- TXT golden output contains readable text without avoidable Markdown syntax.
- Every Anki row has the expected columns and no raw embedded row breaks.
- Export writes only to the backend picker destination.
- A failed export leaves an existing destination unchanged.
- Selectable-text PDF import produces editable Markdown without modifying the source PDF.
- Image-only PDF import returns an actionable no-OCR result.
- PDF export produces a readable artifact without changing the authoritative Markdown.

Real flashcard-based Anki export belongs to Phase 2.

## 8. Frontend State and Error UX

Integrate the hardened backend without changing the established paperlike visual language.

### Changes

- Model workspace startup as `checking`, `none`, `open`, or `error`.
- Restore the default workspace before listing notes.
- Show the current workspace name in the titlebar.
- Do not turn the expected no-workspace state into an error banner.
- Preserve the previous note list when refresh fails.
- Route tag, export, recovery, and reconciliation errors through one visible error path.
- Prevent stale note loads and tag loads from updating a newer selection.
- Show file-status indicators in the list and editor.
- Keep the desktop note list visible after opening a note.
- Keep a compact save-state indicator visible at narrow widths.
- Use semantic progress output for imports, exports, and reconciliation.

### Tests

- Restored workspace loads notes and updates the titlebar.
- First-run import creates or restores the default workspace.
- Export and tag failures leave the editor and current data usable.
- A delayed old note request cannot replace a newer selection.
- Missing notes show cached content and recovery actions.
- The desktop note list stays mounted after a note opens.

## 9. Accessibility and Regression Coverage

Complete this work after the state flows are stable.

### Changes

- Use a shared accessible dialog implementation for onboarding, imports, deletion, conflicts, and recovery.
- Add initial focus, focus containment, Escape handling, and focus restoration.
- Ensure closed panels are not tabbable or exposed as active content.
- Add keyboard behavior to export and filter menus.
- Add consistent `:focus-visible` treatment using existing design tokens.
- Respect reduced-motion preferences.
- Add a dedicated virtualization regression test.
- Add a complete Phase 1 lifecycle integration test.
- Add centralized logging privacy tests.
- Add a Windows CI lane for path behavior, the packaged SQLite driver, Wails build, and launch smoke.

### Tests

- Render thousands of notes and assert that only a bounded visible subset is mounted.
- Navigate dialogs, menus, tabs, and recovery actions using the keyboard.
- Verify workspace create, import, edit, external reconcile, missing recovery, export, close, and reopen in one integration test.
- Verify logs exclude note bodies, file contents, absolute source paths, secrets, and representative PII.

## Validation

Run focused tests for each change, followed by the full suite:

```bash
go test ./...
go vet ./...
CGO_ENABLED=0 go test ./...

cd frontend
npm run typecheck
npm run test
```

Final Phase 1 validation also includes:

- `go test -race ./...` with concurrent import, reconciliation, and workspace-switch scenarios.
- A Windows Wails build and launch smoke.
- Workspace switching during import.
- External-edit conflict resolution.
- Missing-file restoration and relinking.
- Export through native pickers.
- Restart persistence.
- Corrupt-database behavior.
- Manual log inspection for content and secret leakage.

## Recommended Delivery Order

1. Safe file operations.
2. Versioned SQLite foundation.
3. Recoverable note mutations.
4. Reconciliation and edit conflicts.
5. Recovery and file watching.
6. Workspace-bound import and export jobs.
7. Export correctness and PDF support.
8. Frontend state and error UX.
9. Accessibility, integration coverage, Windows CI, and final smoke validation.

Phase 2 starts only after these Phase 1 foundation checks pass.
