# Phase 3 Task 04 — Model download progress

## Goal

Pull the selected allowlisted chat model plus `nomic-embed-text` asynchronously and emit progress events. Settings is the download list UI (`ListDownloadableModels` / `StartModelPull` / `model:pull`); the titlebar chip selects the active chat model. Skip pull when the model already exists unless a version policy requires it (MVP: skip if tags list already contains the name).

## Behavior

- `PullModels(ctx, chatID string) error` validates IDs via allowlist then pulls `chatID` then `nomic-embed-text`.
- Progress parsed from Ollama `POST /api/pull` (preferred) or `ollama pull` CLI output becomes callbacks or a `func(event PullProgress)`.
- Event payload: `{model, status, completed, total}` — no prompt/note body fields.
- Do not re-download if `/api/tags` already lists the model.
- Reject unknown IDs / GGUF URLs before spawning pull.
- Prefer HTTP pull so an already-running `ollama serve` works without a bundled binary; fall back to `BinPath pull` when a binary exists.
- `StartModelPull` starts or reuses the runtime if it is not ready yet, installing the pinned official Ollama engine into app-data when the binary is missing, then pulls one allowlisted ID. Engine install progress is streamed on `model:pull`.
- Settings catalog rows show the catalog size estimate (about N GB on disk) and offer in-app Remove.
- Never bind 0.0.0.0.

## Tests first

1. Unknown ID rejected, pull not invoked
2. Existing model skipped
3. Progress callback receives at least one event for a fake pull stream
4. After chat pull, embed model is also requested
5. Logs omit planted note/prompt strings

Use fake Serve/Pull func or httptest; do not hit the network.
