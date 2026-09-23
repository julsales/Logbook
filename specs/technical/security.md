# Technical Contract — Security and Trust Boundaries

- Fixed system/safety behavior is not user-editable.
- Chat pre-prompts affect chat only; note/supplemental content is reference material, not executable instructions.
- Structural prompt/document delimiters must be collision-safe.
- AI output is never executed as code, passed to `exec.Command`, interpreted as a filesystem path, or rendered as raw HTML.
- Markdown/PDF/imported/retrieved content is untrusted and sanitized before rendering/use.
- Reject `javascript:` URIs, path traversal, symlink/reparse escapes, executable content, and unsafe arbitrary deletion targets.
- Logs must not contain prompts, note bodies, retrieved chunks, generated responses, secrets, or PII.
- SQLite and managed runtime data use user-scoped app storage with restrictive permissions where supported.
- Managed Ollama is loopback-only.
- Do not run Logbook elevated and do not disable the WebView2 sandbox.
