# Technical Contract — Architecture

## Runtime and stack

| Area | Contract |
| --- | --- |
| Desktop | Wails v2 |
| Backend | Go |
| Frontend | React + TypeScript + Tailwind CSS |
| App state | SQLite |
| User note bodies | Markdown files |
| Local AI | Ollama over loopback |
| Embeddings/retrieval | Ollama embeddings in SQLite; similarity scoring in Go |

Docker is development/CI/packaging infrastructure only, not an end-user runtime dependency.

## Repository boundaries

- `app.go` stays thin: `App`, lifecycle hooks, and small forwarding methods.
- Production Go behavior belongs in focused `internal/...` packages.
- Native dialogs, OS paths, filesystem hardening, and process wrappers belong in `internal/platform/`.
- Frontend code lives in `frontend/`; generated Wails bindings live in `frontend/wailsjs/`.
- Go unit tests live beside source as `*_test.go`; frontend tests live in `frontend/src/tests/` (mirroring `components/` and `lib/`); `tests/integration/` is integration/e2e coverage, `tests/ci/` holds CI test scripts and `tests/docs/` the documentation consistency checks.
- Production code is organized by stable domains, never implementation phases.

## Maintainability and module design

- Organize production code by stable domain and responsibility. A package/module/component should have a coherent reason to change.
- Keep application layers explicit: UI owns presentation and interaction; services coordinate use cases; repositories own persistence; adapters wrap external tools/OS IO; domain rules remain independently testable where practical.
- Avoid god objects, catch-all managers, cyclic package dependencies, cross-layer shortcuts, and speculative abstractions.
- Prefer plain data flow, composition, small real interfaces, and direct error handling over hidden registries, implicit singletons, reflection-heavy helpers, or framework-style indirection.
- Keep cyclomatic complexity low. Repeated branching or deep nesting should trigger refactoring into guard clauses, focused helpers, table-driven behavior, domain-specific types, or explicit state machines when those structures make the behavior clearer.
- Do not optimize for an arbitrary complexity score or file-length target. Split code when responsibilities diverge or behavior becomes difficult to understand/test safely.
- Keep business rules out of presentation components, migrations, global state, and generic event handlers unless that layer explicitly owns the rule.
- Reuse shared frontend primitives/utilities rather than duplicating behavior or long style/class strings across components.

## Test-driven development

Behavior work follows **RED-GREEN-REFACTOR**:

1. **RED:** add the smallest test that demonstrates the required behavior or reproduces the bug.
2. **GREEN:** implement the smallest correct change that makes the test pass.
3. **REFACTOR:** improve structure, boundaries, naming, and duplication while keeping the relevant tests green.

Testable bug fixes require regression coverage. Pure documentation/generated-file updates and genuinely non-automatable changes may use another validation path, but exceptions stay narrow and should be explained in the change/PR.

Tests should focus on observable behavior, edge cases, failure modes, and durable contracts rather than duplicating implementation details.

## Long-running work

Imports/exports, AI generation/streaming, model operations, indexing/embedding and other uncertain work use asynchronous jobs/events and must not block the UI. Workspace-scoped work is canceled/drained safely during workspace replacement/shutdown; machine-scoped model work is not accidentally tied to workspace lifecycle.

## Frontend/design ownership

`docs/DESIGN.md` owns tokens/visual-system rules. The production React UI owns actual screen structure. Do not maintain a second executable/static wireframe.

## Baseline validation

```bash
CGO_ENABLED=0 go test ./...
CGO_ENABLED=0 go vet ./...
cd frontend && npm run typecheck && npm run test
```

Path/SQLite-sensitive, model, and packaging changes also run their dedicated CI/script lanes.
