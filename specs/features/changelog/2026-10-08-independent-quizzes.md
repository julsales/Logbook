# 2026-10-08 — Quizzes no longer replay flashcards

Issue #103 separates quiz generation from flashcards. The note panel starts an offline quiz from the note body when the user is not confirming a typed model proposal. That fallback blanks one word from the note text, skips fenced code, and keeps the blank in the prompt. It does not copy flashcards. Model-generated quizzes stay on the typed `propose_quiz` tool and still require a preview before the attempt is stored.
