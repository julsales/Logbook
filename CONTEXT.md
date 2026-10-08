# Logbook — Project Context

This is the living record of **human-confirmed, durable project decisions** and shared terminology. It exists so decisions made in conversation do not disappear when an agent/session changes.

It is intentionally short. Detailed behavior belongs in focused specs linked from `specs/README.md`; implementation history belongs in changelogs and `specs/history/`.

## How agents maintain this file

A durable user decision is one that changes or constrains product behavior, UX, architecture, scope, repository workflow, or shared terminology.

When the user/maintainer makes a durable decision:

1. Record or update the concise current decision here.
2. Reconcile the relevant **focused spec** in the same change.
3. Add a dated changelog entry when preserving rationale/history will help future work.
4. If the decision replaces an older one, move/mark the older entry under **Superseded decisions** with the date and replacement instead of silently deleting it.

Do not add transient debugging hypotheses, exploratory ideas, agent preferences, or implementation details that are already obvious from code/tests. Do not infer a user decision that was never made.

If this file conflicts with an old phase/task document, this file and the current focused specs win. If it conflicts with tested current behavior unexpectedly, surface the inconsistency and reconcile it rather than silently choosing one.

## Current durable decisions

### Documentation and agent context — 2026-09-15

- The root `PLAN.md` is retired as an active source of truth. Its Phase 1 hardening snapshot is preserved under `specs/history/phase-1/hardening-plan.md` for regression/debugging context.
- The standalone `wireframe/` implementation is retired. The production React UI is the screen-structure source of truth; `DESIGN.md` owns design tokens/system rules.
- Completed phase/task specs remain available under `specs/history/` because they contain useful original intent, boundaries, tests, and bug-regression context. They are historical reference only, not current requirements.
- Current specs are split into focused domain files and routed through `specs/README.md` so agents load only the context needed for a task.
- Dated changelogs remain part of the repository as decision/rationale history.
- The Matt Pocock engineering-skill setup remains supported through `docs/agents/issue-tracker.md`, `docs/agents/triage-labels.md`, and `docs/agents/domain.md`.
- Agents must keep durable user decisions alive by updating this file and the affected focused spec in the same change.

### Data ownership and recovery

- Markdown files are authoritative for user-authored note body content; SQLite is authoritative for app-managed state.
- Edit conflicts use last-write-wins with user notification and a recovery snapshot of displaced content.
- User content/history must not be silently deleted or overwritten during reconciliation/recovery.

### Import and PDF scope

- Selectable-text PDF import/export is supported; OCR for image-only PDFs remains expansion scope.
- First-run import may create/restore the default workspace rather than requiring a separate manual setup step.

### Quizzes are independent of flashcards — 2026-10-08

- A quiz is generated from the reconciled note body or the current selection. It does not read or replay flashcards.
- `propose_quiz` is its own typed tool. A quiz payload rejects flashcard fields, and a flashcard payload rejects quiz fields.
- The note panel starts an offline quiz from the reconciled vault file by blanking one word. Chat quiz start uses the current selection when one is present, and otherwise that same reconciled note. The accepted answer is not readable from the prompt, fenced code is skipped, and this fallback is not the source of truth for model-generated quizzes. Model quizzes are confirmed `propose_quiz` proposals.

### Agent-generated study artifacts — 2026-09-17

- Local chat models may propose flashcards or quiz questions through allowlisted study tools. Tool calls and schema-constrained JSON are protocol adapters. Quiz and flashcard payloads are validated separately.
- Generated flashcards and quizzes always stop at a typed preview. Flashcards are persisted and quiz attempts are started only after an explicit user confirmation; consuming a proposal twice must not duplicate durable study data.
- The production protocol default is selected from reproducible local-model evaluations of correctness, safety, and latency. A protocol fallback, if retained, is bounded to one explicit retry and never loops or persists partial output.
- Evaluations cover the compatible chat models already installed on the machine, skip embedding-only models explicitly, do not download weights, and never store note bodies, prompts, or raw model responses in reports.

## Shared terminology

Add only terminology that agents and contributors need to use consistently across issues, specs, code, and tests.

- **Side chat / note chat:** AI chat scoped to the active note/selection; it does not silently use cross-note retrieval.
- **General chat:** cross-note RAG chat over indexed notes and approved supplemental knowledge-base documents, with citations.
- **Historical task spec:** completed implementation instructions retained for debugging/rationale; not a current product contract.
- **Focused spec:** a current, topic-specific contract linked by `specs/README.md`.
- **Study-tool candidate:** the typed, untrusted payload from a local-model protocol adapter. Flashcards and quizzes each have their own shape and validator.

## Superseded decisions

Keep replaced decisions here when their history may explain existing code/tests. Include the replacement date and pointer to the new decision/spec.

_None recorded yet._
