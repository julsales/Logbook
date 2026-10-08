# 2026-10-08 — Quizzes no longer replay flashcards

Issue #103 separates quiz generation from flashcards. The note panel starts an offline quiz from the note body when the user is not confirming a typed model proposal. That fallback asks about a section or blanks a word; it does not print the accepted answer in the prompt, and it does not copy flashcards. Model-generated quizzes stay on the typed `propose_quiz` tool and still require a preview before the attempt is stored.
