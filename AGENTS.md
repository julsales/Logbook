# Logbook

> Your paperlike study log. Import from Obsidian, Notion, PDFs. Local AI turns them into flashcards and summaries. Everything stays on your machine.

## Stack
- **Desktop:** Wails v2 (Go backend + React/TypeScript frontend, single native Windows binary)
- **Backend:** Go — file sync, Ollama calls, PDF/Markdown parsing, RAG pipeline
- **Frontend:** React + TypeScript + Tailwind CSS + react-window (virtualized lists)
- **DB:** SQLite via go-sqlite3 — WAL mode, `PRAGMA cache_size=10000`
- **AI:** Ollama (local, hardware auto-detect via gopsutil + NVML) + BYOK fallback (OpenAI/Anthropic/Gemini)
- **Embeddings:** nomic-embed-text via Ollama + sqlite-vec
- **PDF:** pdfcpu (Go). OCR (future): gosseract (Tesseract)
- **Sync:** Notion API (REST, 15min polling), Obsidian vault (fsnotify filesystem watch)
- **TTS (future):** Kokoro PT-BR or ElevenLabs
- **Logging:** log/slog (stdlib) + lumberjack (file rotation), Wails logger adapter

## Architecture — Critical contract
- **Sync Go functions** → only ops under 50ms (Wails bindings)
- **Async Wails events** → everything else (AI, import, sync, embeddings, network)
- Worker pool capped at NumCPU() goroutines
- fsnotify incremental — only changed files reindexed
- Ollama streaming via /api/generate, cancelable via context
- Pre-computed embeddings in SQLite — recalculated only on content change

> [!warning] Inverting this contract after the frontend is built requires extensive refactoring.

## Design — Paperlike
- **Light:** warm cream `#F5F0E8` base, `#F0EBE0` surfaces, `#EBE5D8` elevated, `#E0D8C8` borders
- **Dark:** Everforest-inspired (`#232A2E` base)
- **Typography:** IBM Plex Serif (body), JetBrains Mono (code)
- **Corners:** 4px — not sharp, not pill
- **Layout:** titlebar (44px) / icon sidebar (56px) / note list (260px) / main area (flex) / AI drawer (340px)

## Performance Rules — All mandatory
- **Go (PA-01→06):** goroutines for long ops, worker pool NumCPU, sync.Map cache, streaming cancelable, pre-computed embeddings, fsnotify incremental
- **SQLite (PA-07→11):** WAL mode, indexes on source/tag/updated_at, 500-token chunks, cache_size=10000, batch transactions
- **React (PA-12→15):** react-window (~15 visible rows), 200ms search debounce, skeleton loaders on all async, client-side filtering

## Tiers

### Free
- Ollama unlimited (RN-01), BYOK unlimited (RN-02)
- 3 workspaces, 500 notes — upgrade prompt on limit but access maintained (RN-03)
- Obsidian vault + PDF import (RN-04)
- Summaries, flashcards, basic quiz, FSRS flashcard scheduling, review history (RN-05)
- Manual tags and organization (RN-06)
- Markdown/JSON/Anki export (RN-07)
- Unidirectional Obsidian sync — import only (RN-08)

### Pro — R$5–7/mo or R$45–55/yr (~35% off, Stripe or LemonSqueezy)
- Notion sync via polling (RN-10)
- Imported PDFs copied internally — originals not watched (RN-11)
- Physical notebook OCR (RN-22)
- Advanced quiz/exam simulation, FSRS note scheduling, review analytics, multi-note study plans (RN-23)
- Cloud/premium TTS (RN-24)
- Batch AI workflows, custom prompts, advanced automation (RN-25)
- 14-day trial, no credit card — data preserved after expiry (RN-19)
- License per email, up to 2 devices (RN-20)
- Offline up to 7 days, license check 1x/week (RN-21)

### Common
- All data stored locally — nothing sent to developer servers (RN-12)
- Version conflicts: last-write-wins, user notified (RN-09)

## AI Rules
- First run: detect VRAM (NVML) + RAM (gopsutil), show a filtered list of compatible Ollama models sorted by quality (RN-13)
- Highlight one recommended model (best quality that fits in VRAM) — user picks from the list, not forced
- Display VRAM/RAM usage estimate per model (e.g., "mistral:7b-q4_K_M — ~4.4 GB VRAM")
- Model choice saved in settings, changeable anytime — not locked to onboarding
- No Ollama + no BYOK: AI disabled with message, app doesn't break (RN-14)
- Summaries and flashcards cached in SQLite, regenerated on demand (RN-15)
- Fixed system prompt, not user-editable in MVP (RN-16)
- Flashcards: 3–10 per note, content-dependent (RN-17)
- AI-generated flashcards auto-enroll in FSRS review queue (state = New)
- FSRS engine: go-fsrs library, default 90% desired retention, 4 ratings (Again/Hard/Good/Easy)

## Security

### Local Data
- SQLite DB in user-scoped app data directory — never world-readable
- BYOK API keys encrypted at rest via Windows DPAPI (OS keychain abstraction)
- No plaintext secrets in config files, logs, or SQLite
- Exported files written only to user-chosen directories
- WAL/SHM files inherit same ACLs as the `.db` — they leak data if left unprotected
- All SQL uses parameterized queries — never concatenate user input into statements

### Network Surface
- Ollama: bind to `127.0.0.1` only, verify on startup — reject if bound to `0.0.0.0`
- Ollama port (`11434`): validate that the responding process is actually Ollama (DNS rebinding defense)
- BYOK: HTTPS-only, TLS 1.2+ enforced
- Notion API: OAuth token scoped read-only, stored via DPAPI
- License check: HTTPS, fails open (offline grace per RN-21)

### Input Validation
- Markdown/PDF imports: sanitize before render — no `<script>`, `javascript:` URIs, or executable content
- Notion API responses: validate schema before persisting, reject malformed payloads
- File paths: canonicalize, reject path traversal (`..`, symlink escape)
- AI-generated content: rendered as plain text or sanitized Markdown — never raw HTML

### AI / Prompt Injection
- Imported documents are **untrusted input** — they may contain hidden adversarial instructions (indirect prompt injection)
- System prompt and user content must be separated via clear delimiters in every Ollama/BYOK call
- AI output is never executed as code, used in file paths, or passed to `exec.Command`
- Only download Ollama models from official library — no arbitrary GGUF URLs in MVP (model poisoning defense)
- If the app gains agentic capabilities post-MVP, enforce allowlisted tool calls + human-in-the-loop for destructive actions

### Process Isolation
- Wails WebView2 runs with default Chromium sandbox — do not disable
- Go backend exposes no HTTP server beyond Wails IPC
- No `exec.Command` for user-controlled inputs — use Go-native libraries only
- DLL sideloading defense: ship WebView2 loader with fully qualified paths, do not rely on default DLL search order
- Never run the app with elevated (admin) privileges — exacerbates any exploit chain
- Allow WebView2 Evergreen runtime to auto-update — do not pin or bundle a stale version

### Logging
- Logs never contain API keys, tokens, or note content
- Diagnostic exports strip PII — metadata, error codes, and stack traces only
- Debug mode gated behind explicit user opt-in, never default

## Testing
- **Go:** `go test ./...` — unit tests for all packages, table-driven
- **Frontend:** Vitest + React Testing Library — component and hook tests
- **E2E:** Manual smoke tests per phase (no Playwright in MVP)
- **SQLite:** Migration tests — schema creates cleanly, indexes exist
- **CI:** `go vet`, `golangci-lint`, `tsc --noEmit` on every commit

## MVP Roadmap (8 weeks, Windows-first)
- **Phase 1 (Weeks 1-4):** Wails + React + TS + Tailwind setup, full layout, Obsidian import, PDF import, note editor, SQLite, manual tags, basic export
- **Phase 2 (Weeks 5-6):** Ollama integration, hardware detection, AI summaries, flashcards, FSRS flashcard scheduling, basic quiz, review history, AI panel
- **Phase 3 (Weeks 7-8):** Notion API, BYOK, source filters, full-text search, onboarding
- **Out of scope:** bidirectional Obsidian sync, advanced quizzes, FSRS note scheduling, FSRS parameter optimization, OCR, cloud TTS, Google Drive, payment system, macOS/Linux, mobile

## Forbidden
- No raw HTML — Tailwind only
- No emojis in UI text (semantic exceptions OK)
- No blocking the UI — async Wails events or bust
