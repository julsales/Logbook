# Technical Contract — Local AI / Ollama

- AI language metadata is static and links official family sources. Qwen and Llama list an explicit documented subset; aggregate multilingual claims alone do not justify a per-language fluency claim. Missing metadata means unverified, not proven unsupported.
- Native OS locale resolution lives in `internal/platform`; preference persistence and fixed system directives live in `internal/ai`. Chat and both study protocols share the same directive builder, and changes apply on the next request.
- Managed Ollama is loopback-only (`127.0.0.1:11434`); never bind it to `0.0.0.0`.
- A healthy compatible Ollama already running on loopback may be reused.
- Text chat completions (chats, summaries, study actions) and study-tool calls use native `/api/chat` with the same `num_ctx` for a given model (Auto: the largest of 8k/16k/32k whose f16 KV cache fits next to the weights in GPU memory, or half of RAM capped at 16k on CPU; or the Settings choice, capped by the model; [0039](../../docs/decisions/0039-the-chat-context-window-fits-the-model-and-gpu.md)) and `keep_alive` (30m). The OpenAI-compatible endpoint cannot set the context window, the server default truncates long prompts from the start, and a different `num_ctx` between requests reloads the model ([0037](../../docs/decisions/0037-general-chat-is-a-conversation-with-a-new-chat-button.md)).
- When the managed engine is absent, the pinned official Ollama release is installed into app-managed storage on a user-triggered model pull; ordinary startup must not trigger an engine download.
- Engine/model downloads are allowlist/checksum constrained and expose progress/cancellation.
- Hardware-aware chat-model recommendations come from the supported catalog rather than a disconnected UI allowlist.
- When no catalog chat model fits the detected memory budget, the smallest-model fallback remains a recommendation only; the picker and download list must not label it hardware-compatible.
- Model removal uses the managed Ollama API/path and never accepts arbitrary filesystem deletion targets.
- `nomic-embed-text` is reserved for embeddings rather than selectable chat output.
- A pull of any model other than `nomic-embed-text` also pulls `nomic-embed-text` in the same job when `/api/tags` does not list it: the chat model first, then the embedding model, same job id and cancel. The chat model's `model:pull` `done` event carries `next: "nomic-embed-text"` while the job goes on; progress and the final `done`/`canceled`/`error` event name the embedding model. If the embedding pull fails, the chat model stays installed and done, and the error event on `nomic-embed-text` says so. Nothing extra happens when the embedding model is installed, when it is the model pulled, or when the installed list cannot be read.
- Model/runtime operations are machine-scoped and should not be accidentally canceled by workspace lifecycle unless the operation itself depends on a workspace.
- Study-tool generation supports two Ollama transports over the same loopback-only client boundary: native function/tool calls and JSON Schema-constrained output. Both are non-streaming, response-bounded, and decoded into the same domain candidate.
- Unknown tool names, multiple ambiguous calls, malformed/oversized arguments, and payloads that fail domain validation are rejected. A fallback transport, if enabled by evaluation evidence, performs at most one retry.
- The opt-in study-tool evaluator discovers installed models, runs fixed fixtures without downloading weights, and records aggregate validity, safety, duration, and token metrics without raw prompts/documents/responses.
- Managed Ollama and hardware-probe subprocesses must run without visible console windows on Windows.

- Study-tool evaluations intersect installed allowlisted chat models with the catalog hardware-compatible set before sending requests; incompatible installed models are reported as `hardware_incompatible`. CPU-only machines use the existing RAM budget, and an empty compatible set evaluates no models.
- Reports rank protocols across all evaluated models by pass rate, then median wall latency, separately from the best model/protocol pair. The global protocol recommendation supports the production transport decision; the best pair does not replace the user-selected model.
