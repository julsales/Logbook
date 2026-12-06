---
topic: Logbook — User Stories
project: Logbook
created: 2026-06-19
updated: 2026-06-26
version: v0.2 — MVP
---

# Logbook — User Stories

> User-facing stories derived from the current business rules, feature matrix, roadmap, and technical architecture.

## Purpose

This file converts business rules and product use cases into user stories. Business rules remain authoritative for tiering, monetization, and AI governance; this file explains the expected user-facing behavior.

## Free User Stories

### Notes And Ownership

- As a free user, I can create notes manually so I can start studying without importing anything.
  - Rules: RN-04, RN-05, RN-26
  - Use cases: manual note creation, editable Markdown notes
- As a free user, I can import an Obsidian vault so I can reuse my existing notes.
  - Rules: RN-04, RN-09
  - Use cases: Obsidian import, import-only sync, filesystem watch
- As a free user, I can import PDFs so I can study documents inside Logbook.
  - Rules: RN-04, RN-11
  - Use cases: selectable-text PDF import, internal PDF copy
- As a free user, I can import TXT files so I can turn plain text into editable notes.
  - Rules: RN-04, RN-26
  - Use cases: TXT import, Markdown/plain-text normalization
- As a free user, I can edit notes in Markdown so my study material remains human-editable and portable.
  - Rules: RN-05, RN-26
  - Use cases: Markdown editor, preview, hand editing
- As a free user, I can organize notes with manual tags and folders so I control my own taxonomy.
  - Rules: RN-06
  - Use cases: manual organization, basic folders, source filters
- As a free user, I can export my material to Markdown, TXT, JSON, Anki, and PDF so I keep ownership of my work.
  - Rules: RN-07
  - Use cases: portable export, sharing, printing, Anki review

### Model Configuration

- As a free user, I can use embedded Ollama without installing a separate AI runtime so setup is simple.
  - Rules: RN-01, RN-14
  - Use cases: bundled Ollama, child process lifecycle, local model cache
- As a free user, I can let Logbook detect my hardware and recommend a model so I do not need to understand VRAM or model sizes.
  - Rules: RN-14
  - Use cases: VRAM/RAM detection, official Ollama catalog filtered by estimated load, tool-calling preference
- As a free user, I can see the download progress while Logbook pulls the recommended model and embedding model so I know when AI is ready.
  - Rules: RN-14
  - Use cases: ollama pull progress stream via Wails events, download ETA, auto-download nomic-embed-text
- As a free user, I can override the recommended model and pick any compatible Ollama model myself so I can choose my own speed/quality trade-off.
  - Rules: RN-14
  - Use cases: catalog picker on the titlebar and AI surfaces, filtered by VRAM compatibility, changeable anytime
- As a free user, I can change the local chat model at any time so I can switch between smaller/faster models and larger/smarter ones without reinstalling.
  - Rules: RN-14, RN-16
  - Use cases: titlebar/AI chip persisted to SQLite `settings.chat.model`, regeneration on demand when model changes, previous cached outputs preserved until regenerated
- As a future expansion user, I can provide my own cloud API key so I can use cloud AI without Logbook billing me for tokens if BYOK is ever enabled.
  - Rules: RN-02, RN-15
  - Use cases: optional BYOK provider setup, API key stored locally, explicit opt-in cloud backend
- As a free user, I can see which AI backend is currently active so I know where my requests are being processed.
  - Rules: RN-01, RN-14
  - Use cases: backend status indicator in titlebar, Ollama green/red dot, backend label in Settings
- As a future expansion user, I can choose whether a cloud backend is enabled after the local backend so optional BYOK never overrides the local-first default silently.
  - Rules: RN-01, RN-02, RN-14, RN-15
  - Use cases: local-first backend default, explicit BYOK opt-in, clear active-backend indicator
- As a free user, I can see all downloaded models with their names and disk sizes so I know what is cached locally.
  - Rules: RN-14
  - Use cases: download list in Settings, model name, Installed vs Download, currently-cached indicator
- As a free user, I can delete a downloaded model so I can free disk space when I no longer need it.
  - Rules: RN-14
  - Use cases: delete model from cache, confirmation dialog, Ollama model removal
- As a free user, I can download additional Ollama models beyond the recommended one so I can experiment with different models for different study needs.
  - Rules: RN-14
  - Use cases: official catalog download list in Settings, ollama pull additional models including nomic-embed-text, download progress for each, skip if already present

- As a free user, I can keep using Logbook even when no AI backend is working so my notes and past work are never held hostage.
  - Rules: RN-15
  - Use cases: graceful degradation, AI features disabled with message, notes/export/manual organization still functional

### Study Loop

- As a free user, I can generate a summary from a note so I can review the important points quickly.
  - Rules: RN-05, RN-16, RN-17, RN-27
  - Use cases: local summary generation, fixed prompt, cached output
- As a free user, I can edit AI summaries by hand so generated text becomes my own study material.
  - Rules: RN-27
  - Use cases: editable Markdown summary artifact
- As a free user, I can generate flashcards from a note so I can practice recall.
  - Rules: RN-05, RN-16, RN-17, RN-18, RN-28
  - Use cases: 3-10 cards per note, cached generation
- As a free user, I can edit, delete, add, or reorder flashcards so the deck matches how I study.
  - Rules: RN-28
  - Use cases: editable flashcard records
- As a free user, I can review flashcards with FSRS so practice is scheduled intelligently.
  - Rules: RN-05
  - Use cases: FSRS flashcard scheduling, Again/Hard/Good/Easy ratings
- As a free user, I can see flashcard review history so spaced repetition remains consistent over time.
  - Rules: RN-05
  - Use cases: local review log, timestamps, scheduling continuity
- As a free user, I can take a basic quiz from a note so I can test myself.
  - Rules: RN-05, RN-16, RN-17, RN-29
  - Use cases: basic quiz/practice mode, generated questions
- As a free user, I can review a note in Socratic tutor mode so I can discover gaps by answering guided questions instead of only reading explanations.
  - Rules: RN-05, RN-16, RN-19, RN-20, RN-31
  - Use cases: one-question-at-a-time tutoring, source-grounded follow-up questions, misconception probing, concise rescue explanation when stuck
- As a free user, I can start Socratic review from a note, failed quiz, or weak flashcard so Logbook can turn mistakes into guided practice.
  - Rules: RN-05, RN-19, RN-20, RN-29
  - Use cases: study-this action, post-quiz guided review, weak-card remediation
- As a free user, I can keep, edit, retake or regenerate the quizzes of a note so practice stays reusable without becoming note content.
  - Rules: RN-29
  - Use cases: quiz attempts, regeneration, retake flow

### AI Chat

- As a free user, I can ask a side chat about the note I am currently reading so I get context-aware answers from that note.
  - Rules: RN-19
  - Use cases: CAG side chat, active document context
- As a free user, I can switch the study chat into Ask, Explain, or Socratic modes so I can choose between direct answers and guided questioning.
  - Rules: RN-19, RN-20, RN-31, RN-39
  - Use cases: mode toggle, note-scoped tutor, general helper, direct explanation mode
- As a user in the later cross-note chat phase, I can ask a general chat across my Logbook notes so I can find connections across my study material.
  - Rules: RN-20
  - Use cases: RAG over indexed note chunks, vector search, general-purpose cross-note chat distinct from note-specific side chat
- As a user in the later cross-note chat phase, I can add supplemental Markdown, TXT, or PDF references in Settings so general chat can use extra knowledge without turning it into regular notes.
  - Rules: RN-20, RN-30
  - Use cases: supplemental knowledge base, Settings-managed reference corpus
- As a free user, I can set chat-only instructions so I can tune chat behavior without changing summaries, flashcards, or quizzes.
  - Rules: RN-31
  - Use cases: chat pre-prompt settings, prompt scoping
- As a user in the later cross-note chat phase, I can see citations when possible so I can understand which notes or supplemental sources informed an answer.
  - Rules: RN-20
  - Use cases: source citation, note/KB item attribution
- As a free user, I can ask the study chat to create flashcards from the current note or selected section so I can turn confusion into practice without leaving the chat.
  - Rules: RN-05, RN-16, RN-18, RN-19, RN-28, RN-40, RN-41, RN-42
  - Use cases: chat-triggered flashcard generation, selected-section cards, confirmation before saving
- As a free user, I can ask the study chat to quiz me on the current note or selected section so I can start practice naturally from conversation.
  - Rules: RN-05, RN-16, RN-19, RN-29, RN-40, RN-42
  - Use cases: chat-triggered quiz, note-scoped quiz, selected-section quiz
- As a user, I can use Socratic mode in note-specific chat first and later in general chat so guided questioning works both inside one note and eventually across my study library.
  - Rules: RN-19, RN-20, RN-30, RN-39
  - Use cases: side-chat Socratic tutoring first, later general-chat Socratic exploration, source-grounded follow-up questions

## Pro User Stories

### Pro Rollout Order

- **Pro Phase 1 — Advanced Study Value:** note-level FSRS, advanced quiz/exam simulation, analytics, due-notes queue, multi-note study plans.
- **Pro Phase 2 — Monetization Foundation:** licensing, trials, activation, device limits, offline grace.
- **Pro Phase 3 — Integrations And Capture:** Notion import, Google Drive import, bidirectional Obsidian sync, OCR, premium TTS, advanced export automation.
- **Pro Phase 4 — Multi-Device And Scale:** P2P sync, selective sync, batch AI workflows, later collaboration if approved.
- **Rule:** paid activation should follow meaningful Pro study value, not precede it.

### Expansion Stories — Licensing

- As a new user, I can try Pro for 14 days without a credit card so I can evaluate advanced workflows before committing.
  - Rules: RN-33
  - Use cases: no-card trial activation, Pro features enabled immediately, trial expiry reminder at day 12 and 14
- As a Pro user, I can activate my license with my email so Logbook recognizes my subscription across my devices.
  - Rules: RN-34, RN-37
  - Use cases: email-based license key, Stripe/LemonSqueezy activation, license stored locally and checked 1x/week
- As a Pro user, I can see my license status and how many of my 2 allowed devices are active so I can manage activations.
  - Rules: RN-34, RN-37
  - Use cases: device list in Settings, deactivate remote device, license status indicator
- As a user, I can use Logbook without creating any cloud account — a local profile is optional and my study data never needs an account to work.
  - Rules: RN-38
  - Use cases: local-only identity, no forced sign-up, Pro features work with license key only, no cloud profile required

### Expansion Stories — Cross-Device Sync (P2P)

- As a Pro user, I can sync my Logbook data between my own devices so my notes, study progress, and settings follow me across my computers.
  - Rules: RN-36
  - Use cases: P2P sync between 2 devices, Syncthing-compatible transport, notes/SQLite/settings synced
- As a Pro user, I can trust that my sync data travels directly between my devices — never stored on or routed through Logbook servers.
  - Rules: RN-36
  - Use cases: end-to-end encrypted P2P transport, no cloud intermediary, user owns the sync path
- As a Pro user, I can see sync status in the app so I know whether my devices are up to date.
  - Rules: RN-36
  - Use cases: sync status indicator, last-synced timestamp, conflict resolution summary
- As a Pro user, I can choose which folders or workspaces sync between devices so I can keep some study material device-specific.
  - Rules: RN-36
  - Use cases: per-workspace sync toggle, selective sync, bandwidth-conscious design
- As a trial user, I can test cross-device sync during the 14-day trial so I can evaluate whether it fits my multi-device workflow.
  - Rules: RN-33, RN-36
  - Use cases: trial includes all Pro features, sync testing with 2 devices during trial period

> **Privacy note:** Cross-device sync uses peer-to-peer transport (like Syncthing). Your data moves directly between your devices — Logbook servers never see, store, or route your study material. The app facilitates the connection; you control the data.

### Expansion Stories — Integrations And Sync

- As a Pro user, I can import from Notion so I can study pages and databases from my existing workspace.
  - Rules: RN-11
  - Use cases: Notion API import, OAuth, configurable polling
- As a Pro user, I can enable bidirectional Obsidian sync so edits can move between Logbook and my vault.
  - Rules: RN-09, RN-10
  - Use cases: bidirectional sync, conflict handling, last-write-wins notification
- As a Pro user, I can connect Google Drive later so I can bring in docs and slides from my cloud storage.
  - Rules: future Google Drive sync scope, RN-24
  - Use cases: Google Drive sync, .docx and slides import

### Expansion Stories — Advanced Study Workflows

- As a Pro user, I can run advanced quiz or exam simulation so I can practice under more realistic test conditions.
  - Rules: RN-23
  - Use cases: timed exams, mixed-note tests, explanations, weak-area tracking
- As a Pro user, I can run batch AI workflows so I can generate summaries, flashcards, or quizzes across many notes at once.
  - Rules: RN-25
  - Use cases: batch generation, automation, scale workflows
- As a Pro user, I can generate multi-note synthesis or study plans so I can prepare across multiple topics.
  - Rules: RN-23
  - Use cases: multi-note study guides, weekly plans
- As a Pro user, I can access retention analytics and spaced-repetition optimization so I can identify weak areas and improve scheduling.
  - Rules: RN-23, RN-43, RN-44, RN-45
  - Use cases: retention analytics, weak-card detection, FSRS note scheduling for whole notes/topics
- As a Pro user, I can see a due-notes queue separate from my due flashcards so whole-note review does not get mixed up with card review.
  - Rules: RN-23, RN-43
  - Use cases: today's study queue, due notes list, due flashcards list
- As a Pro user, I can finish an active-recall note review and rate how well I remembered the note so Logbook can schedule the whole note for a future revisit.
  - Rules: RN-43, RN-44, RN-45
  - Use cases: note review rating, Again/Hard/Good/Easy confirmation, next review date
- As a Pro user, I can use quiz, Socratic review, self-summary, or an explicit mark-reviewed action to create/update a note-level review event so active study sessions strengthen my scheduling history.
  - Rules: RN-44, RN-45
  - Use cases: active recall review flows, suggested rating from quiz performance, user-confirmed final rating
- As a Pro user, I can use advanced AI auto-tagging so large libraries are easier to organize.
  - Rules: RN-06
  - Use cases: suggested tags, taxonomy cleanup
- As a Pro user, I can use custom prompt templates and output formats so advanced workflows match my study style.
  - Rules: RN-25, RN-31
  - Use cases: custom prompts/templates beyond chat-only pre-prompts
- As a Pro user, I can use advanced export automation so I can automate recurring Anki or custom export workflows.
  - Rules: RN-25
  - Use cases: recurring Anki sync, custom export pipelines
- As a Pro user, I can use physical notebook OCR so I can turn photos of handwritten notes into study material.
  - Rules: RN-22
  - Use cases: photo-to-text OCR, physical notebook capture
- As a Pro user, I can use cloud or premium TTS later so I can listen to summaries with better voices.
  - Rules: RN-24
  - Use cases: premium TTS, external voice provider

## Business And Licensing Stories

- As a free user, I can keep accessing my local content even after hitting plan limits so my work is not held hostage.
  - Rules: RN-03
  - Use cases: upgrade prompt without data lockout
- As a trial user, I can try Pro for 14 days without a credit card so I can evaluate advanced workflows safely.
  - Rules: RN-33
  - Use cases: no-card trial, blocked Pro features after trial, data preserved
- As a paying user, I can use one license on up to two devices so the subscription fits personal study workflows.
  - Rules: RN-34
  - Use cases: license per user, two simultaneous devices
- As an offline user, I can keep using the app during the license grace period so temporary network loss does not block studying.
  - Rules: RN-35
  - Use cases: weekly license check, seven-day offline grace
- As the product owner, I can keep core local learning free while charging for scale, automation, integrations, and recurring infrastructure.
  - Rules: tier principle, RN-01 through RN-09, RN-22 through RN-25
  - Use cases: ethical freemium boundary, product trust

## Explicit Non-Stories And Boundaries

- Manual note creation is not the same thing as import; both exist in Phase 1.
- Chat pre-prompts do not affect summaries, flashcards, or quizzes.
- Quizzes are saved study artifacts of a note, not hand-authored Markdown notes.
- PDF export is a rendered/sharable view, not the authoritative source format.
- Slides export is post-MVP and may become Pro if it becomes a classroom workflow feature.
- Developer servers do not receive user study data by default.
- Cross-device sync is device-to-device P2P only — no cloud sync option exists or is planned. This is a product trust guarantee, not a technical limitation.
- Per-feature model routing (different model for chat vs summaries vs flashcards) is not an MVP concern — one active model per backend serves all AI features.
- Flashcard and quiz creation are chat-invoked study actions, not separate chat modes.
- Cross-device sync, licensing, and Notion import are expansion-stage workflows, not prerequisites for the first shippable local MVP.
- FSRS data tables may exist before the study loop ships, but user-facing FSRS behavior starts with flashcard review rather than the Phase 1 note foundation.
