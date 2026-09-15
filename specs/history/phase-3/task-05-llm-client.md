# Phase 3 Task 05 — LLM client and prompt isolation

## Goal

Add an OpenAI-compatible HTTP client against embedded Ollama for later summaries/actions. No UI. No persistence.

## Behavior

- POST to `http://127.0.0.1:<port>/v1/chat/completions` (OpenAI-compatible).
- Host must be 127.0.0.1; reject 0.0.0.0.
- Model ID must pass `ValidateModelID`.
- System prompt is a **fixed** MVP string (not user-editable).
- User/imported note content is sent in a separate user message wrapped in clear delimiters, e.g.
  `BEGIN_UNTRUSTED_DOCUMENT` ... `END_UNTRUSTED_DOCUMENT`.
- Never concatenate untrusted text into the system prompt.
- Before sending a completion, perform a local Ollama protocol preflight against `/api/tags` and reject responses that are not valid Ollama-shaped JSON. This is a compatibility check, not authentication of the listening process: a hostile local process able to bind the loopback port can spoof HTTP responses. Closing that threat requires a process/socket trust anchor outside this HTTP client.
- Any completion URL override must remain plain HTTP on literal `127.0.0.1`, target `/v1/chat/completions`, and must not carry user info, query, or fragment components.
- Stream optional later; this task may be non-streaming complete JSON.
- AI output is returned as plain text. Never executed, never used as a path, never passed to exec.
- slog must not include prompts, note bodies, or model responses (log status/model id only).

## Tests first

1. Request JSON has system message without document text, user message with delimiters containing the document
2. Reject unknown model / GGUF
3. Reject 0.0.0.0 host
4. Logs omit planted document and planted assistant text
5. HTTP stub returns a completion; client returns the assistant content string

Package `internal/ai`. httptest only; no real Ollama.
