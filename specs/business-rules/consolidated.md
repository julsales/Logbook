---
topic: Logbook — Business Rules
project: Logbook
created: 2026-06-10
updated: 2026-06-26
version: v0.2 — MVP
---

# Logbook — Business Rules

> Monetization, access tiers, AI governance rules, and user-story source of truth for product behavior.

- [[Projects/Logbook/specs/business-rules/index|Business Rules Index]]
- [[Projects/Logbook/specs/business-rules/user-stories|User Stories]]
- [[Projects/Logbook/specs/business-rules/changelog/2026-06-26|Changelog 2026-06-26]]

---

## 1. Access Tiers

Two tiers: **Free** and **Pro**. Division principle: **core local learning and data ownership stay Free**. Pro monetizes convenience, external integrations, advanced automation, high-complexity workflows, and recurring infrastructure.

> Updated: 2026-06-11 — see [[specs/business-rules/changelog/2026-06-11]] and [[research/business-rules/2026-06-11]]

### 1.1 Free Tier

| ID    | Rule                                                                                                                              |
| ----- | --------------------------------------------------------------------------------------------------------------------------------- |
| RN-01 | Local Ollama unlimited — processing on user's machine                                                                             |
| RN-02 | BYOK (own API key) is optional expansion scope. If enabled later, API cost is billed directly to the user                       |
| RN-03 | Limit of 3 workspaces and 500 total notes. On reaching limit: upgrade prompt, but access maintained                               |
| RN-04 | Local Obsidian vault, PDF import, TXT import, and manual note creation are available. Notion and Google Drive are Pro             |
| RN-05 | Manual note CRUD, summaries, flashcards, basic quiz/practice mode, FSRS flashcard scheduling, and flashcard review history are Free. Generic review-state schema may exist earlier, but user-facing FSRS behavior begins with the flashcard study loop |
| RN-06 | Manual tags/basic organization are Free. Advanced AI auto-tagging can be Pro                                                      |
| RN-07 | Markdown/TXT/JSON/Anki export and PDF export are Free to preserve portability and support sharing/printing                        |
| RN-08 | Slides export is a later enhancement (Post-MVP) and may be Pro if it becomes a classroom workflow feature                         |
| RN-09 | Unidirectional Obsidian sync (import) is Free. Bidirectional sync is Pro                                                          |

### 1.2 Pro Tier

| ID    | Rule                                                                                                                               |
| ----- | ---------------------------------------------------------------------------------------------------------------------------------- |
| RN-10 | Version conflict resolved by last-write-wins. User notified                                                                        |
| RN-11 | Notion sync via polling (default: 15 min). Not realtime                                                                            |
| RN-12 | Imported PDFs copied to internal directory. Changes to original do not propagate                                                   |
| RN-13 | All data stays local: Markdown files are authoritative for note bodies; SQLite is authoritative for app-managed state. No data is sent to developer servers |
| RN-22 | Physical notebook OCR is Pro as an advanced capture workflow                                                                       |
| RN-23 | Advanced quiz/exam simulation, FSRS note scheduling for notes/topics, spaced-repetition optimization, analytics, and multi-note study plans are Pro |
| RN-24 | Cloud/premium TTS is Pro; local basic TTS can be reconsidered later if cheap and reliable                                          |
| RN-25 | Batch AI workflows, custom prompts/templates, and advanced automation are Pro                                                      |
| RN-46 | Cross-device sync, licensing/payments, and Notion import are expansion-stage workflows. They must not be treated as blockers for shipping the core local MVP                         |

---

## 2. AI and Model Rules

| ID    | Rule                                                                                                                                                                                                                                                                       |
| ----- | -------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- |
| RN-14 | First run: detect hardware and suggest compatible Ollama models. User confirms → auto-download recommended model + nomic-embed-text via `ollama pull`. Progress streamed in UI. Models cached in `%APPDATA%/Logbook/models/`. Chat model is chosen from the titlebar/AI-surface chip (`settings.chat.model`); empty means the hardware recommendation. Settings splits this across same-width cards: Active Model reports the chip's selection and whether it is on disk, and Models lists installed models, the hardware recommendation, and the rest of the catalog behind a filterable fixed-height scroll. Every catalog row carries a plain-language summary. A running download can be stopped, and a downloaded model can be removed to reclaim disk space; removal and oversized downloads both confirm in place. |
| RN-15 | No local AI backend available: AI features disabled with message — app does not break. If BYOK is added later, the same graceful fallback rule still applies                                                                                                                |
| RN-16 | Summaries, flashcards, quiz answers, and chat answers are cached in SQLite. Regenerated only on demand                                                                                                                                                                     |
| RN-17 | System generation prompt fixed internally. Not editable in MVP                                                                                                                                                                                                             |
| RN-18 | Flashcards: minimum 3, maximum 10 per note, depending on content size                                                                                                                                                                                                      |
| RN-19 | Side AI chat uses CAG for the currently open note/document; it answers only from that note context when single-doc mode is active                                                                                                                                          |
| RN-20 | General AI chat uses RAG over indexed Logbook notes plus supplemental knowledge base entries; it is the general cross-note chat surface, distinct from note-specific side chat. Answers may cite source notes and KB items and use the vector store for multi-document retrieval                                                                             |
| RN-26 | Notes are editable Markdown files end-to-end. Users can hand-edit imported notes and exported notes                                                                                                                                                                        |
| RN-27 | AI summaries are editable Markdown artifacts. Users may revise them by hand; regeneration is on demand only                                                                                                                                                                |
| RN-28 | AI flashcards are editable records. Users may add, edit, delete, or reorder cards manually                                                                                                                                                                                 |
| RN-29 | AI-generated quizzes are generated artifacts, not hand-authored content. Users can retake/regenerate, but the quiz bank/attempts themselves are not edited like notes                                                                                                      |
| RN-30 | Supplemental knowledge base is configured in Settings and is used only by general chat RAG                                                                                                                                                                                 |
| RN-31 | Chat pre-prompts are scoped to chat only. They must not change the fixed system prompt used for summaries, flashcards, or quizzes                                                                                                                                          |
| RN-39 | Chat supports multiple interaction modes — Ask, Explain, and Socratic — for both note-specific side chat and general chat. Mode changes alter reply style, not storage or prompt-scoping boundaries                                               |
| RN-40 | Chat may act as a command surface for study actions: users can request flashcard generation or quiz start from the current note or selected section without leaving chat                                                               |
| RN-41 | Chat-triggered flashcard creation requires a confirmation step before saving generated cards to persistent study data                                                                                                                                   |
| RN-42 | Flashcard creation, quiz start, summarization, and explanation are chat-invoked study actions/skills, not separate chat modes. They can be summoned from Ask, Explain, or Socratic mode when scope is clear                         |
| RN-43 | Phase 2 FSRS schedules individual flashcards only. Any future note/topic scheduling must be a separate expansion/Pro layer that schedules whole notes/topics/study sessions rather than creating more flashcards |
| RN-44 | Note-level FSRS reviews are created only from active recall flows such as quiz, Socratic review, self-summary, or explicit mark-reviewed actions — not passive reading alone                         |
| RN-45 | Quiz or Socratic performance may suggest a note-level FSRS rating, but the final Again/Hard/Good/Easy rating must be user-confirmed before scheduling is updated                         |

---

## 3. Monetization Rules

## 3.1 Post-MVP Pro Rollout Order

| Phase | Intent | Included Pro Scope |
|-------|--------|--------------------|
| **Pro Phase 1** | prove paid study value before monetization plumbing dominates the roadmap | RN-23 first: advanced quiz/exam simulation, note/topic FSRS scheduling, analytics, spaced-repetition optimization, multi-note study plans |
| **Pro Phase 2** | activate monetization only when Pro value is real | RN-32 through RN-35 and RN-37 through RN-38: pricing, trial, device/license rules, offline grace, activation |
| **Pro Phase 3** | expand integrations and capture workflows | RN-11, RN-22, RN-24, RN-25 and related future import/export rules: Notion, OCR, premium TTS, batch workflows, advanced automation |
| **Pro Phase 4** | extend across devices and larger workflows | RN-36 plus related sync/scale workflows: cross-device P2P sync, sync status, selective sync, later collaboration if approved |

**Rollout principle:** Do not ship monetization infrastructure before there is at least one compelling Pro-only study workflow to justify it.

| ID | Rule |
|----|------|
| RN-32 | Pro price: R$5–7/mo or R$45–55/yr (~35% discount). Stripe or LemonSqueezy |
| RN-33 | 14-day Pro trial without credit card. After trial, Pro features blocked — data preserved |
| RN-34 | License per user (email), not per machine. Up to 2 simultaneous devices |
| RN-35 | License check online 1x/week. App works offline up to 7 days |
| RN-36 | Cross-device P2P sync via Syncthing-compatible transport (Pro). Data moves directly between user devices — never stored on or routed through Logbook servers. End-to-end encrypted. User controls which workspaces sync |
| RN-37 | License activation via email + license key. Stripe or LemonSqueezy handles billing. Logbook stores license locally and checks validity 1x/week. Pro features gated behind active license check |
| RN-38 | Local identity is optional. No cloud account required. Users can activate Pro with a license key alone. Full functionality available without any online profile |
