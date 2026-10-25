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

### CI artifact storage — 2026-10-20

- Pull requests keep packaging and smoke tests. Windows PR installers and AppImage PR uploads expire after one day, allowing manual installation and downstream distro smoke tests. PRs do not upload the standalone Windows executable.
- New pushes cancel superseded CI runs for the same PR. Closing or merging a PR triggers cleanup of its CI artifacts, without deleting release assets or artifacts belonging to open PRs.
- Version-tag releases retain their packaging uploads and publication flow.

### RAG evaluation — 2026-10-25

- RF08 evaluates ENEM and general-chat retrieval separately with 40 and 20 human-reviewed relevance queries. Hit@8 uses the first eight eligible results; MRR uses the full eligible production ranking, without the UI result cap.
- Faithfulness, citation support, and answer relevance require two distinct human raters; no LLM judge or fabricated annotations. Query candidates are explicitly synthetic and unreviewed until the team supplies relevance judgments.
- General chat currently exposes turn-level source references. Citation evaluation requires human alignment to verbatim answer sentences; unaligned references are unsupported. Reports name this protocol instead of claiming the app emits inline citations.
- RF08 chunk identities distinguish source files and repeated occurrences, remaining stable when the same source-file inventory is rebuilt with different SQLite ids. Positive reference-support judgments require both a verbatim answer claim and an excerpt of its captured source; this measures support under human alignment, not model-emitted inline citation accuracy.
- Experiment evidence stays in the ignored ML workspace. Aggregate reports omit note bodies, prompts, and generated answers and distinguish real/synthetic/mixed provenance.

### Branch naming — 2026-10-25

- Branch names must never contain `codex`; use descriptive names such as `feat/`, `fix/`, or `docs/`.

### Documentation and agent context — 2026-09-15

- The root `PLAN.md` is retired as an active source of truth. Its Phase 1 hardening snapshot is preserved under `specs/history/phase-1/hardening-plan.md` for regression/debugging context.
- The standalone `wireframe/` implementation is retired. The production React UI is the screen-structure source of truth; `DESIGN.md` owns design tokens/system rules.
- Completed phase/task specs remain available under `specs/history/` because they contain useful original intent, boundaries, tests, and bug-regression context. They are historical reference only, not current requirements.
- Current specs are split into focused domain files and routed through `specs/README.md` so agents load only the context needed for a task.
- Dated changelogs remain part of the repository as decision/rationale history.
- The Matt Pocock engineering-skill setup remains supported through `docs/agents/issue-tracker.md`, `docs/agents/triage-labels.md`, and `docs/agents/domain.md`.
- Agents must keep durable user decisions alive by updating this file and the affected focused spec in the same change.

### Engineering workflow and maintainability — 2026-09-19

- Non-trivial behavior changes and testable bug fixes follow strict **RED-GREEN-REFACTOR**. Testable bug fixes include a regression test that fails before the fix and passes after it.
- Production code is organized into focused, cohesive modules/packages by stable domain and responsibility. Avoid god objects, catch-all managers, cyclic dependencies, cross-layer shortcuts, and phase-shaped production code.
- Keep cyclomatic complexity low by refactoring excessive branching and nesting into clearer responsibilities, guard clauses, focused helpers, table-driven dispatch, domain types, or explicit state machines as appropriate.
- There is no arbitrary numeric cyclomatic-complexity limit unless repository tooling later adopts and enforces one; readability and safe testability are the governing constraints.
- Prefer simple, explicit, testable code and narrow boundaries over clever abstractions, speculative interfaces, hidden indirection, or framework-style magic.

### Data ownership and recovery

- Markdown files are authoritative for user-authored note body content; SQLite is authoritative for app-managed state.
- Edit conflicts use last-write-wins with user notification and a recovery snapshot of displaced content.
- User content/history must not be silently deleted or overwritten during reconciliation/recovery.

### Import and PDF scope

- Selectable-text PDF import/export is supported; OCR for image-only PDFs remains expansion scope.
- First-run import may create/restore the default workspace rather than requiring a separate manual setup step.

### Machine Learning track scope (SR1 revision) — 2026-10-20

- The revised proposal `docs/proposal/Logbook_Revisao_SR1.pdf` defines the ML scope; its contract lives in `specs/features/ml-track.md`.
- Front A: ENEM questions (`maritaca-ai/enem`, 393 without images) are retrieved by the embedding submodel; a local LLM generates three derived questions per base question; a binary classifier over human `questao_valida` labels filters them before the quiz and flashcards.
- Front B: a Qwen3-1.7B model fine-tuned with QLoRA on role-inverted SocraticChat drives Socratic mode, falling back to the current instruction when the model is missing.
- The student simulator, bootstrap dataset, mastery estimation, Smart Review custom model, automatic quiz adaptation, Airflow, MQTT, local API, and technical dashboard are out of scope. FSRS is the learner-performance signal.
- Every reported ML result states whether it comes from real or synthetic data; 2024 ENEM is the single held-out test window.

### Generated Wails bindings — 2026-09-15

- Generated bindings remain versioned under `frontend/wailsjs/` for frontend builds and typechecking from a clean clone.
- Ordinary local build/install commands skip binding regeneration and `go.mod` syncing. Regenerate bindings explicitly only after exported Wails methods change.

### Managed background processes — 2026-09-15

- On Windows, Logbook-managed Ollama and hardware-probe subprocesses run without opening visible console windows.

## Shared terminology

Add only terminology that agents and contributors need to use consistently across issues, specs, code, and tests.

- **Side chat / note chat:** AI chat scoped to the active note/selection; it does not silently use cross-note retrieval.
- **General chat:** cross-note RAG chat over indexed notes and approved supplemental knowledge-base documents, with citations.
- **Historical task spec:** completed implementation instructions retained for debugging/rationale; not a current product contract.
- **Focused spec:** a current, topic-specific contract linked by `specs/README.md`.
- **Base question / derived question:** an ENEM question used as generation input, and one of the three question-answer pairs a local LLM generates from it.
- **`questao_valida`:** the binary human label for a derived question (consistent with the answer key, same content, standalone, single correct answer).

## Superseded decisions

Keep replaced decisions here when their history may explain existing code/tests. Include the replacement date and pointer to the new decision/spec.

_None recorded yet._
