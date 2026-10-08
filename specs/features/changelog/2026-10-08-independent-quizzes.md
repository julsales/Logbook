# 2026-10-08 — Quizzes no longer replay flashcards

Issue #103 separates quiz generation from flashcards. Starting a quiz reads the note body and uses the explicit offline fallback when no model proposal is being confirmed. Flashcards on the same note are not copied into quiz questions. Model-generated quizzes stay on the typed `propose_quiz` tool and still require a preview before the attempt is stored.
