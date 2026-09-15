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
- Unit tests live beside source; `tests/integration/` is integration/e2e coverage.
- Production code is organized by stable domains, never implementation phases.

## Long-running work

Imports/exports, AI generation/streaming, model operations, indexing/embedding and other uncertain work use asynchronous jobs/events and must not block the UI. Workspace-scoped work is canceled/drained safely during workspace replacement/shutdown; machine-scoped model work is not accidentally tied to workspace lifecycle.

## Frontend/design ownership

`DESIGN.md` owns tokens/visual-system rules. The production React UI owns actual screen structure. Do not maintain a second executable/static wireframe.

## Baseline validation

```bash
CGO_ENABLED=0 go test ./...
CGO_ENABLED=0 go vet ./...
cd frontend && npm run typecheck && npm run test
```

Path/SQLite-sensitive, model, and packaging changes also run their dedicated CI/script lanes.
