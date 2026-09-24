# Phase 3 Task 02 — Ollama lifecycle

## Goal

Implement embedded Ollama process lifecycle in `internal/ai` so later tasks can health-check before enabling AI. No model download UI, no LLM generation, no frontend panel.

## Behavior

- Extract or locate a bundled/fixed `ollama` executable path under app data (`…/Logbook/ollama/`). Linux keeps the official tarball layout (`bin/ollama` + `lib/ollama`) so the runner can load ggml; Windows keeps `ollama.exe` next to `lib/ollama`. If the binary is missing, the first model pull downloads the pinned official Ollama release into that directory (checksum-verified). Tests inject a fake binary/command or a tiny archive over httptest.
- Spawn `ollama serve` as a **child process** with `OLLAMA_HOST=127.0.0.1:11434` and `OLLAMA_MODELS` pointing at app-managed models dir.
- Health-check: poll `GET http://127.0.0.1:11434/api/tags` until 200 or timeout.
- Validate the listener is actually Ollama (response shape / Server identity). Reject a non-Ollama process occupying 11434.
- Reject/fail if bind address would be `0.0.0.0`.
- Graceful shutdown on `Shutdown`:
  - Windows: `taskkill` or `cmd.Process.Kill()` with 5s context timeout then force
  - Unix: SIGTERM → 5s → SIGKILL
- If spawn/health fails, return a typed error so the app can disable AI later. Do not crash the process.
- Logs must never include note bodies, prompts, or model responses (lifecycle logs: pid, host, status only).

## Tests (required)

Write failing tests first:

1. Spawn + health-check + ready + graceful shutdown against a fake HTTP server / fake command.
2. Reject `0.0.0.0` bind.
3. Reject non-Ollama process on 11434.
4. Logging test: no secrets/note bodies.

## Wiring

- Package: `internal/ai` (lifecycle types). Keep `app.go` thin if you must expose `StartAIRuntime`/`Shutdown` — prefer not adding Wails UI bindings yet unless needed for compilation.
- No `internal/phase3` folders.

## Forbidden

- No `ollama pull`, no model allowlist UI, no summaries.
- Do not download real models.
- Do not bind `0.0.0.0`.
