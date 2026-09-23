# 2026-08-28 — Residual WebView and binary hardening

**Decision:** Consume picker approvals after one import/export/relink use; keep workspace sqlite paths reusable after a single folder pick. Open files on Windows by handle with `FILE_FLAG_OPEN_REPARSE_POINT`. Tighten CSP with `script-src-attr`, `form-action`, `frame-ancestors`, and worker/child `'none'`. Pin the bundled Ollama binary SHA-256 on first successful validate and reject later tampering. Allow only mailbox-shaped `mailto:` links and intercept Markdown context-menu "Open link".

**Rationale:** Session-wide path allowlists, Lstat-then-Open on Windows, and unpinned app-data binaries left a same-origin WebView XSS able to reuse a picked path or replace `ollama`. Wails still needs `'unsafe-eval'` / `'unsafe-inline'`; those stay documented.

**Status:** decided
