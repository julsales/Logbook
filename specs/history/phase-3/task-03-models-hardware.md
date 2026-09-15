# Phase 3 Task 03 — Model catalog and hardware recommendation

## Goal

Recommend an official Ollama chat model from VRAM/RAM by filtering a catalog of compatible sizes, preferring models with strong tool calling. Reject unknown model IDs and arbitrary GGUF URLs. Users pick the active chat model from the titlebar/AI-surface chip. Settings is a download list of official catalog models (including `nomic-embed-text`), not the active-model picker.

## Catalog (official library names only)

Chat models are the built-in `ChatCatalog()` in `internal/ai` (not a frozen four-ID table). Each entry has an official Ollama ID, default-tag weight in GB, and a Logbook tool-calling preference rank. Current set:

- Qwen3 (preferred for tools/agents): `qwen3:30b`, `qwen3:14b`, `qwen3:8b`, `qwen3:4b`, `qwen3:1.7b`
- Qwen2.5 (strong tools fallback): `qwen2.5:14b`, `qwen2.5:7b`, `qwen2.5:3b`
- Llama (compatibility): `llama3.1:8b`, `llama3.2:3b`
- Kept valid, ranked lower: `gemma3:4b`, `mistral:7b`

Embeddings (always required later):

- `nomic-embed-text`

Reject:

- unknown IDs
- any string containing `://`, `.gguf`, `http`, `https`, `file:`
- empty / whitespace

Do not ingest HuggingFace GGUF catalogs, arbitrary URLs, or community file paths. LM Studio-style *behavior* (estimate load, keep only what fits, rank remaining) is the reference; the catalog and ranking are Logbook's.

## Hardware mapping

Use injected VRAM GB and RAM GB (do not require real NVML in unit tests). Production `ProbeHardware` reads RAM from the OS and NVIDIA VRAM from `nvidia-smi` when present; missing GPU tools mean CPU-only.

Compatible selection:

1. Estimate runtime load as `weightGB * 1.10 + 0.2` (weights + modest KV/overhead).
2. Memory budget is VRAM when VRAM >= 1GB, otherwise 50% of system RAM (CPU path).
3. Keep catalog entries whose estimated load fits the budget.
4. Sort remaining by tool-calling rank (desc), then weight (desc).
5. `ChatModel` is first; `AlternateChat` is the rest; `Compatible` is the full fitted list.
6. If nothing fits, fall back to the smallest catalog ID so the app still has a chat model; `Compatible` stays empty.
7. Embeddings are always `nomic-embed-text`.

Example outcomes (not a second allowlist — they follow the catalog + formula):

| Memory | Typical recommended chat model |
|--------|--------------------------------|
| 4GB VRAM | `qwen3:4b` |
| 6–8GB VRAM | `qwen3:8b` |
| 12GB VRAM | `qwen3:14b` |
| 24GB VRAM | `qwen3:30b` |
| CPU, 8GB RAM | `qwen3:4b` |
| CPU, 16GB RAM | `qwen3:8b` |

User override: `ValidateModelID(id)` succeeds only for cataloged chat IDs or the embed ID. The titlebar and AI-surface chip (`ModelPicker`) list chat catalog models (fitting models first), persist `chat.model` in the existing `settings` table, and empty/invalid stored values fall back to the hardware recommendation. `nomic-embed-text` is not a chat choice. Settings follows `wireframe/index.html` for page chrome (section nav and full-width cards), but its AI panel is superseded in three places and should not be copied back: there is no separate AI Backends card (a dormant backend is one line inside Active Model), there is no BYOK row, and model selection is not Use/Change/Browse. The wireframe's per-model Delete survives as Remove. Active Model, Models, and Chat Pre-Prompt are same-width siblings, each holding one job. Model rows share one column grid (ID plus catalog summary, size, flag, action); the non-recommended catalog sits in a filterable fixed-height (`h-52`) scroll region so it never stretches the page. Rows call `StartModelPull` even if Ollama is not yet marked ready, `CancelModelPull` stops a running pull, and `RemoveModel` deletes a downloaded model after an in-place confirmation. Do not render a native `<select>`, a card per catalog entry, a narrower nested box, or Use/Change/Browse chrome.

`App.RecommendedChatModel` stays hardware-only. `App.SelectedChatModel` / `SetSelectedChatModel` / `ListChatModelChoices` are the picker bindings. Chat study actions resolve the stored override via `ResolveChatModel`.

## Tests first

1. Among models that fit, highest tool-calling rank wins (Qwen3 over Mistral/Gemma)
2. Compatible list includes every catalog entry that fits and no entry that does not
3. 4GB VRAM excludes 7B/8B/14B/30B class models
4. Reject unknown IDs and GGUF/URL strings
5. Accept every catalog ID plus `nomic-embed-text`
6. Probe parsers: `/proc/meminfo` MemTotal and `nvidia-smi` MiB → GB

Package: `internal/ai` (catalog.go / models.go / hardware.go / probe.go / selection.go). UI: `frontend/src/components/Settings.tsx` and `frontend/src/components/ModelPicker.tsx`.
