# Phase 3 Task 03 — Model allowlist and hardware recommendation

## Goal

Recommend an official Ollama chat model from VRAM/RAM, and reject unknown model IDs and arbitrary GGUF URLs. No download, no UI.

## Allowlist (official library names only)

Chat models (IDs used with `ollama pull`):

- `gemma3:4b`
- `llama3.2:3b`
- `mistral:7b`
- `llama3.1:8b`

Embeddings (always required later):

- `nomic-embed-text`

Reject:

- unknown IDs
- any string containing `://`, `.gguf`, `http`, `https`, `file:`
- empty / whitespace

## Hardware mapping (from technical spec)

Use injected VRAM GB and RAM GB (do not require real NVML in unit tests). A `Hardware` probe interface/func may wrap gopsutil later; tests pass fake numbers.

VRAM selects the quality band. RAM then excludes models that need more system memory than `RAMGB`, including stepping down to a smaller chat model when the VRAM-preferred pick does not fit. If no allowlisted chat model fits (`RAMGB` below 4), `ChatModel` and `Compatible` are empty — do not force `llama3.2:3b`.

| VRAM | Recommended chat model |
|------|------------------------|
| 4GB | `gemma3:4b` |
| 6GB | `gemma3:4b` (or `llama3.2:3b` as alternate in the filtered list) |
| 8GB+ | `mistral:7b` (or `llama3.1:8b` as alternate) |
| 0 VRAM / CPU only | `llama3.2:3b` |

Always include `nomic-embed-text` as required embedding model in the recommendation result.

User override: `ValidateModelID(id)` succeeds only for allowlisted chat or embed IDs.

## Tests first

1. Table-driven VRAM → recommended ID
2. Filtered compatible list never includes models that do not fit (treat 7B as needing 8GB+ VRAM and 16GB RAM)
3. Reject unknown IDs and GGUF/URL strings
4. Accept allowlisted IDs
5. Low RAM steps down the VRAM-preferred chat model (8GB VRAM + 8GB RAM must not recommend 7B/8B)
6. RAM below 4GB yields no chat recommendation (do not return `llama3.2:3b`)

Package: `internal/ai` (models.go / hardware.go). No Wails bindings.
