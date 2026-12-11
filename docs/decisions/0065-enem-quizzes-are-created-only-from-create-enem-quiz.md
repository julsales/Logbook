# 0065. ENEM quizzes are created only from Create ENEM quiz

- Status: Accepted
- Date: 2026-12-10

## Context

The Quiz tab had two ENEM entries: the "Create ENEM quiz" button in the header, which writes a multiple-choice quiz draft, and a "Questões do ENEM" section below the quizzes, with "Generate from ENEM questions" and a one-step quiz of the note's derived questions ([0022](0022-enem-derived-questions-in-the-quiz-and-as-flashcards.md)). That one-step quiz stores only the question and the text of the correct alternative, so it ran as typed answers. Testing v0.1.0, the maintainer decided that an ENEM quiz is never open answer, it is multiple choice like the exam, and asked to remove the section and keep only the header button, marked as ML.

## Decision

- The Quiz tab creates ENEM quizzes only through "Create ENEM quiz", which writes a multiple-choice draft. The button carries the ML badge.
- The "Questões do ENEM" section, its "Generate from ENEM questions" button and the one-step quiz of derived questions are removed. This replaces the "quiz source of their own" part of [0022](0022-enem-derived-questions-in-the-quiz-and-as-flashcards.md); the rest of 0022 stands.
- Derived questions are still stored by every ENEM generation and still become flashcards after confirmation in the flashcards tab.

## Consequences

- No ENEM quiz runs with typed answers.
- New derived questions for flashcards come from creating an ENEM quiz; there is no generation without a quiz in the interface.
