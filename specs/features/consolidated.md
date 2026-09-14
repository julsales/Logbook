---
topic: Logbook — Features & Roadmap
project: Logbook
created: 2026-06-10
updated: 2026-09-14
version: v0.2 — MVP
---

# Logbook — Features & Roadmap

> Complete feature matrix with priority tiers and phased development plan.

> Updated: 2026-06-26 — roadmap rescaled into smaller implementation phases. Phase 4 is note-specific CAG chat, Phase 5 is cross-note RAG, and integration/commercial workflows moved to expansion scope.

---

## 1. Feature Matrix

### 1.1 MVP — Free Tier

| Feature                    | Description                                                                            | Priority |
| -------------------------- | -------------------------------------------------------------------------------------- | -------- |
| Import Obsidian Vault      | Native folder-picker flow for selecting an Obsidian vault, then recursive .md reading and real-time filesystem watch | MVP      |
| Import PDFs                | Native file-picker flow for selecting PDFs, then text/metadata extraction via pdfcpu. Selectable-text PDFs | MVP      |
| Import TXT                 | Native file-picker flow for selecting plain `.txt` files, then import as editable Markdown/plain-text note content | MVP      |
| Manual note creation       | Create a new blank note directly inside Logbook without importing from an external source | MVP |
| Note editor                | Markdown editor with preview. Notes are stored as editable Markdown, not opaque rich-text blobs | MVP |
| Auto AI summary            | Generates editable Markdown note summary via local LLM. User can revise by hand; regenerated only on demand | MVP |
| AI flashcards              | Editable question/answer pairs from the note. User can edit, delete, or add cards manually | MVP |
| Basic quiz / practice mode | Generated self-test questions from the current note. Quiz attempts/results are not hand-edited; regenerate or retake instead | MVP |
| FSRS flashcard scheduling  | Spaced repetition for flashcards using FSRS. Cards start as New and support Again/Hard/Good/Easy | MVP |
| Flashcard review history   | Local review log with timestamps. Required for FSRS continuity                         | MVP      |
| Side AI chat — CAG         | Context-aware note-specific chat for the currently open note/document. Supports Ask, Explain, and Socratic modes plus commands over the current note or selected section | Phase 4 |
| General AI chat — RAG      | Chat over Logbook notes plus user-added supplemental knowledge base entries using indexed chunks and vector search. It is the general cross-note chat surface, distinct from note-specific side chat. Supports Ask, Explain, and Socratic modes and answers cite sources where possible | Phase 5 |
| Chat-invoked study actions | Users can summon study actions from chat — create flashcards, start a quiz, summarize, or explain the current note/selected section. These are actions/skills available inside Ask, Explain, and Socratic modes, not separate modes | Phase 4 |
| Supplemental knowledge base | Settings area where users add extra Markdown/TXT/PDF reference material for general chat RAG without turning it into regular notes | Phase 5 |
| Chat pre-prompt settings   | User-defined instruction prefix for side/general chat behavior only. Does not affect summaries, flashcards, quizzes, or fixed system safety prompts | Phase 4 |
| Manual tags / organization | User-owned note organization; manual tags and basic folders                            | MVP      |
| Basic export               | Markdown, TXT, JSON, Anki, and PDF export to preserve portability and support sharing/printing | MVP |
| Slides export              | Generate a simple slide deck from selected notes/summaries for class presentations      | Post-MVP |
| Source filter              | Chips: All / Obsidian / PDF. Add Notion only when that import exists                    | MVP      |
| Full-text search           | Search by title and tag. Future: semantic search via embeddings                        | MVP      |
| Ollama status              | Green/red dot on titlebar indicating Ollama state                                      | MVP      |

### 1.2 High Priority — Free

| Feature | Description | Priority |
|---------|-------------|----------|
| Hardware / GPU detection | Reads VRAM (`nvidia-smi` when present) and OS RAM, filters the official Ollama catalog by estimated load, and prefers models with strong tool calling. Default is automatic; the titlebar/AI chip lets the user override | High |
| AI model auto-download | On first launch: recommends best model for user's hardware, downloads `ollama pull <model>` + `ollama pull nomic-embed-text` in background with progress bar. Settings shows same-width Active Model, Models, and Chat Pre-Prompt cards; catalog rows carry a plain-language summary, and the non-recommended catalog (including nomic-embed-text) sits in a filterable fixed-height scroll. Downloads can be stopped and downloaded models removed to reclaim disk. Models cached permanently | High |
| AI backend selector | Settings page to switch between Ollama embedded (default) and optional BYOK cloud providers once expansion scope allows them | Expansion |

### 1.3 High Priority — Pro

| Feature                         | Description                                                       | Priority |
| ------------------------------- | ----------------------------------------------------------------- | -------- |
| Notion sync                     | Import via Notion API — pages and databases. Configurable polling | Expansion |
| Bidirectional Obsidian sync     | Edits in app reflect in vault. Conflict: last-write-wins          | Expansion |
| Advanced quiz / exam simulation | Timed exams, mixed-note tests, explanations, weak-area tracking   | Expansion |
| Batch AI workflows              | Generate summaries/cards/quizzes across many notes at once        | Expansion |

### 1.4 Medium Priority

| Feature | Description | Tier | Priority |
|---------|-------------|------|----------|
| AI auto-tagging | Suggested tags and taxonomy cleanup | Expansion / Pro | Medium |
| Spaced-repetition optimization | Scheduling algorithm, retention analytics, weak-card detection | Expansion / Pro | Medium |
| Custom prompts / templates | User-controlled AI prompt templates and output formats | Expansion / Pro | Medium |
| Multi-note synthesis / study plans | Combine multiple notes into study guides and weekly plans | Expansion / Pro | Medium |
| Advanced export automation | One-click recurring Anki sync or custom export pipelines | Expansion / Pro | Medium |

### 1.5 Low Priority — Pro

| Feature | Description | Priority |
|---------|-------------|----------|
| Physical notebook OCR | Photo → text via Tesseract → note created | Expansion / Pro |
| Cloud / premium TTS | Premium voices or external TTS providers | Expansion / Pro |
| Google Drive sync | Import .docx and slides | Expansion / Pro |

---

## 2. Roadmap

### MVP — Shippable Local Study Tool

| Phase | Goal | Scope |
| --- | --- | --- |
| **Phase 1 — Local Note Foundation** | Prove the desktop app works as a local study vault | Wails + React + TypeScript + Tailwind setup; base layout; workspace create/open; SQLite schema/migrations in app-data; manual note CRUD; native file/folder picker flows for Obsidian Markdown, TXT, and PDF import; note editor; manual tags; Markdown/TXT/JSON/Anki/PDF export; generic review tables created now to avoid later schema churn |
| **Phase 2 — Flashcards + FSRS Study Loop** | Add the first real active-recall loop | editable flashcard generation; manual flashcard CRUD; FSRS flashcard scheduling; due queue; review history; Again/Hard/Good/Easy ratings; basic quiz/practice mode |
| **Phase 3 — Local AI Study Tools** | Add the first useful local AI layer | embedded Ollama lifecycle; hardware detection; automatic model recommendation/download; summary generation; AI panel; note-scoped study actions; keep outputs cached and editable where applicable |
| **Phase 4 — Note-Specific Chat** | Add conversational study grounded in one note at a time | side AI chat using CAG for the open note; Ask/Explain/Socratic modes; chat-triggered flashcard generation and quiz launch from the current note or selected section; chat-only pre-prompts |
| **Phase 5 — General RAG + Expansion** | Add cross-note retrieval before optional commercial layers | general AI chat using RAG over indexed note chunks; supplemental knowledge base; citations; search polish; onboarding; optional BYOK or other expansion workflows only if the core experience is already stable |

### Post-MVP / Pro Roadmap

| Pro Phase | Goal | Scope |
| --- | --- | --- |
| **Pro Phase 1 — Advanced Study Value** | Add the first compelling paid study depth layer | advanced quiz / exam simulation; FSRS note scheduling for whole notes/topics; due-notes queue; spaced-repetition optimization; retention analytics; weak-area detection; multi-note synthesis / study plans |
| **Pro Phase 2 — Monetization Foundation** | Add paid activation only once Pro value exists | licensing / payments; trial flow; encrypted local license storage; feature gating; offline grace period; license status/settings UI |
| **Pro Phase 3 — Integrations And Capture** | Expand input and automation workflows without weakening the local-first core | Notion import; Google Drive import; bidirectional Obsidian sync; physical notebook OCR; cloud / premium TTS; advanced export automation; custom prompts/templates |
| **Pro Phase 4 — Multi-Device And Scale** | Extend Logbook across a larger real-world workflow | cross-device P2P sync; selective workspace sync; conflict handling; batch AI workflows; collaboration / sharing if ever approved |

### Later Platform Expansion

- Mobile version
- macOS

Linux ships now as a versioned `Logbook-<version>-x86_64.AppImage` on GitHub Releases (Ubuntu 22.04+/24.04, Debian 12+, Fedora, Arch, openSUSE Tumbleweed, Kubuntu, KDE neon). Windows ships as `Logbook-<version>-amd64-installer.exe`. Plasma is the primary Linux desktop; file dialogs use xdg-desktop-portal. Merges to `main` are not releases.

---

## 3. Monetization Boundary

Free users must be able to import, study, review, organize, and export their own material. Pro improves speed, scale, integrations, and automation — it does not hold user work hostage.

This boundary is intentionally part of the feature spec, not just marketing copy, because it affects product trust and implementation priorities.
