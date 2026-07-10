---
topic: Logbook — Technical Expansion Appendix
project: Logbook
created: 2026-06-26
updated: 2026-06-26
version: v0.2 — Expansion Appendix
---

# Logbook — Technical Expansion Appendix

> Future technical architecture for expansion-stage systems that are explicitly out of the first shippable local MVP.

## Purpose

This appendix keeps future architecture visible without making the core technical spec look heavier than the current roadmap.

Use this file for:
- BYOK cloud backend details
- Notion and other external imports
- cross-device P2P sync
- licensing / activation
- note-level FSRS scheduling
- other expansion-only technical workflows

Do not treat anything here as a core-MVP blocker unless the roadmap changes.

---

## 0. Maintenance Contract

This appendix is the source of truth for expansion-stage technical architecture.

Update it whenever any of the following changes:
- a roadmap phase moves an item out of core scope
- a deferred feature gains enough technical detail to stop living only in feature/business docs
- an expansion item becomes core and must be promoted into `technical/consolidated.md`
- a changelog records a scope shift affecting BYOK, integrations, sync, licensing, or note-level scheduling

Minimum checklist on every roadmap/spec rescope:
- keep `technical/consolidated.md` focused on current-core implementation
- mirror all expansion-only technical details here
- update the project `index.md` if the framing changed
- update the relevant changelog entry in the same pass

## 1. Expansion Delivery Order

1. General cross-note RAG must already be stable.
2. Pro study value should land before monetization plumbing.
3. Optional BYOK may be added if local-first UX remains the default.
4. Integrations and capture come after the core note + study loop + local AI + chat stack is stable.
5. Cross-device sync comes after both product value and monetization foundations are clear.
6. Note/topic FSRS scheduling is a later study-system layer, not part of flashcard FSRS.

## 1.1 Pro Expansion Phase Map

| Pro Phase | Technical focus |
|-----------|-----------------|
| **Pro Phase 1 — Advanced Study Value** | reuse the generic review backend for note/topic scheduling, add due-note queue support, analytics/read models, and advanced quiz flows |
| **Pro Phase 2 — Monetization Foundation** | add encrypted license storage, activation endpoint contract, trial state, feature gates, and offline grace handling |
| **Pro Phase 3 — Integrations And Capture** | add external import adapters, OCR pipeline, premium TTS hooks, and automation/export surfaces without changing the local ownership model |
| **Pro Phase 4 — Multi-Device And Scale** | add P2P sync transport, sync state/events, selective sync, and scale-oriented workflow orchestration |

---

## 2. BYOK Cloud Backend (Expansion)

### 2.1 Backend Slot

| Priority | Backend | Configuration | Use Case |
|----------|---------|--------------|----------|
| 2 | **BYOK (cloud)** | User provides API key for OpenAI / Anthropic / Gemini. HTTPS-only, TLS 1.2+ | Optional expansion-only backend if the product later expands beyond the local-first default |

### 2.2 Constraints

- BYOK is opt-in only.
- Local Ollama remains the default path.
- BYOK must preserve the same UI contract as local AI.
- Secrets must be encrypted at rest via DPAPI/keychain.
- Logs must never contain prompts, note bodies, model outputs, tokens, or API keys.

---

## 3. Note-Level FSRS Scheduling (Expansion / Pro)

### 3.1 Product Boundary

- Flashcard FSRS is the first and only current scheduling layer in the core roadmap.
- Note/topic scheduling is a separate future layer for whole-note review.
- It must not create a second disconnected scheduler.

### 3.2 Backend Reuse Rule

Any future note/topic scheduling must reuse the same generic scheduling backend introduced earlier:

- `review_items`
- `review_logs`

Expected future item types:
- `flashcard`
- `note`
- `topic`

### 3.3 Recall Boundary

- Only active recall flows may update note-level scheduling.
- Passive explanation-only reading/chat must not auto-schedule notes.
- Quiz/Socratic performance may suggest a rating, but the final rating must be user-confirmed.

---

## 4. Cross-Device P2P Sync (Expansion / Pro)

### 4.1 Transport

Cross-device sync uses a **Syncthing-compatible P2P transport** — data moves directly between the user's devices. Logbook servers never store, route, or see user study data.

| Component | Technology | Rationale |
|-----------|-----------|-----------|
| Transport | Syncthing-compatible protocol (block exchange, device discovery, relay) | Battle-tested, end-to-end encrypted, no cloud dependency |
| Discovery | LAN broadcast + global discovery relay | Devices on same network sync directly; remote devices use relays |
| Encryption | TLS 1.3 + per-device key pairs | Data encrypted in transit; at rest already encrypted via local filesystem |
| File sync | Block-level differential sync | Only changed blocks transfer, not entire files |

### 4.2 Sync Scope

| Data type | Synced? | Notes |
|-----------|---------|-------|
| Markdown notes | Yes | All workspace notes |
| SQLite database | Yes | Study progress, flashcards, FSRS state, chat history |
| Settings JSON | Yes | Backend config, model choices, UI preferences |
| Models (GGUF) | No | Too large; re-download locally per device |
| Embedded Ollama binary | No | Re-extracted from installer per device |

### 4.3 Sync Lifecycle

```text
Initial Pairing:
  1. User enables cross-device sync in Settings (Pro required)
  2. Logbook generates a device ID + key pair
  3. User copies pairing code or scans QR on second device
  4. Devices exchange keys, establish trusted connection
  5. Initial full sync (all notes, SQLite, settings)

Ongoing Sync:
  1. fsnotify detects local changes → queues sync events
  2. Remote devices poll or receive push notifications for changes
  3. Block-level diff computed → only changed data transmitted
  4. Conflict detection: last-write-wins with user notification
  5. Sync status reported via Wails events (connected, syncing, up-to-date, error)
```

### 4.4 Privacy Guarantees

- Data moves directly between user devices.
- No Logbook server stores or inspects synced study content.
- All traffic is TLS 1.3 encrypted with per-device keys.
- Users control which workspaces participate in sync.

---

## 5. License Activation & Auth (Expansion / Pro)

### 5.1 Architecture

Logbook does **not** require a cloud account. Users activate Pro with a license key obtained via Stripe or LemonSqueezy.

| Component | Technology | Notes |
|-----------|-----------|-------|
| Payment processor | **Stripe** or **LemonSqueezy** | Handles billing, subscription management, invoice emails |
| License key format | Email-bound opaque token | Generated server-side; validated against payment processor webhook |
| Local storage | Encrypted at rest via **DPAPI** (Windows) / **keychain** (Linux) | Never plaintext in SQLite, config, logs, or crash reports |
| Online check | HTTPS to license validation endpoint | Weekly (7-day window); fails open per offline grace |

### 5.2 Activation Flow

```text
Purchase:
  1. User clicks "Upgrade to Pro" → opens payment link in browser
  2. Stripe/LemonSqueezy handles payment
  3. License key delivered via email

Activation:
  1. User enters email + license key in Logbook Settings
  2. Logbook sends HTTPS validation request (one-time, then 1x/week)
  3. Server confirms → license stored locally (DPAPI-encrypted)
  4. Pro features immediately available

Trial:
  1. User clicks "Start Free Trial" → no payment required
  2. 14-day countdown begins; all Pro features enabled
  3. Reminder at day 12 and day 14
  4. After expiry: Pro features locked, all user data preserved
```

### 5.3 Offline Grace

| Scenario | Behavior |
|----------|----------|
| Online check succeeds | License validity confirmed, grace timer reset |
| Online check fails, within 7-day window | App continues with Pro features |
| Online check fails, beyond 7 days | Pro features locked; prompted to reconnect and verify |
| License revoked (user cancels) | Pro features locked on next successful online check |

### 5.4 Local Identity

- Optional local profile only.
- No cloud account required.
- License email is used only for validation.
- License key must never be logged or stored in plaintext.


---

## 6. External Imports (Expansion)

### 6.1 Notion Import

- Notion stays out of the first shippable local MVP.
- If added later, it should remain import-first, not a required always-on cloud dependency.
- Polling/sync behavior must stay clearly separated from the core local note pipeline.

### 6.2 Google Drive And Other Future Sources

- Google Drive or similar cloud sources are later import workflows, not core storage backends.
- Imported artifacts should still land in the same editable local note/storage model used by the core app.
- Expansion imports must not weaken the Markdown-first local ownership contract.

---

## 7. Other Expansion Workflows

### 7.1 OCR

- Physical notebook OCR is an advanced capture workflow.
- OCR output must remain editable after import and must not bypass the normal note-cleanup/review path.

### 7.2 Analytics And Optimization

- Retention analytics, weak-area detection, and FSRS parameter optimization are later-system layers.
- They depend on stable review history and must not complicate the early study-loop implementation.

### 7.3 Advanced Export / Slides

- Slides and advanced export automation are generated views/workflows, not source-of-truth storage.
- They belong after the core note + study + chat loop is stable.
