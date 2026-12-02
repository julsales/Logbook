# Technical Contract — Security and Trust Boundaries

- Fixed system/safety behavior is not user-editable.
- Chat pre-prompts affect chat only; note/supplemental content is reference material, not executable instructions. General chat puts the pre-prompt in the system message below the fixed note guard and above the output-language directive, escaped like notes; notes stay delimited in the user turn.
- Structural prompt/document delimiters must be collision-safe.
- Note text is escaped for both the structural delimiters and local-model chat-template control tokens before it is sent.
- Text replies drop lines that cite the structural markers and leading/trailing paragraphs that comment on the note's instructions or trust status (they must refer to the note or document) before they are persisted or rendered. Topical mentions of trust or instructions are kept.
- AI output is never executed as code, passed to `exec.Command`, interpreted as a filesystem path, or rendered as raw HTML.
- Model-requested study tools are selected from a fixed allowlist and only decode data. Unknown names/fields never dispatch arbitrary functions, and all candidates pass one strict domain validator before preview or persistence.
- Markdown/PDF/imported/retrieved content is untrusted and sanitized before rendering/use.
- Reject `javascript:` URIs, path traversal, symlink/reparse escapes, executable content, and unsafe arbitrary deletion targets.
- Logs must not contain prompts, note bodies, retrieved chunks, generated responses, secrets, or PII.
- Study-tool evaluation artifacts follow the same privacy boundary: retain model/transport/status/count/timing/token metadata and deterministic fixture scores, never raw private inputs or outputs.
- SQLite and managed runtime data use user-scoped app storage with restrictive permissions where supported.
- Managed Ollama is loopback-only.
- Do not run Logbook elevated and do not disable the WebView2 sandbox.
