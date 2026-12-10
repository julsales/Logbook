# 0066. The study actions offer the ENEM quiz

- Status: Accepted
- Date: 2026-12-10

## Context

The note's study actions had Generate quiz, which asks for the question type ([0062](0062-generating-a-quiz-asks-which-question-type-to-write.md)), but no way to an ENEM quiz, which only the Quiz tab's Create ENEM quiz offered ([0065](0065-enem-quizzes-are-created-only-from-create-enem-quiz.md)). Testing v0.1.0, the maintainer asked for the ENEM quiz right below Generate quiz, and confirmed that the question type stays for the general quiz but never applies to the ENEM quiz.

## Decision

- The study actions show Generate ENEM quiz, with the ML badge, right below Generate quiz while the ENEM model is installed.
- It runs the same checks as Create ENEM quiz (the ENEM model download and the judge that checks the questions) and asks no question type: an ENEM quiz is always multiple choice.
- Generate quiz and Create quiz keep asking the question type, as in [0062](0062-generating-a-quiz-asks-which-question-type-to-write.md).
