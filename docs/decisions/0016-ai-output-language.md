# 0016. AI output language

- Status: Accepted
- Date: 2026-10-25

## Context

Migrated from `CONTEXT.md` on 2026-11-16, when decisions moved to ADRs ([0027](0027-record-decisions-as-adrs.md)). The original wording and its history are in the git history of `CONTEXT.md`.

## Decision

- The bounded `ai.language` preference applies to newly generated chat replies, summaries, flashcards, and quizzes; it does not translate app UI or rewrite existing artifacts. Auto follows the OS locale, falling back to English for unavailable/unsupported locales.
- The fixed system language directive takes precedence over conflicting chat pre-prompts. Pre-prompts remain chat-only, and note guards and structured-output schemas remain intact.
- Language guidance uses documented family-level metadata, without fluency scores. Hardware fit remains a prerequisite; changing language never replaces an explicit model selection. Unverified support is labeled honestly.
