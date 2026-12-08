# 0059. Typed quiz answers are graded by their meaning

- Status: Accepted
- Date: 2026-12-08

## Context

[0052](0052-a-quiz-is-a-saved-artifact-of-its-note.md) checked a typed answer by comparing the text, ignoring only case and spacing, so a right answer with a missing accent or worded differently counted as wrong. Julia reported it and asked for answers that are right to count (LOG-70). This replaces the typed-answer rule of 0052; the rest of 0052 stands.

## Decision

- A typed answer counts when it means the same as the expected one.
- The text comparison runs first, offline: case, accents, sentence punctuation, spacing and articles do not matter, and a word of seven letters or more may have one typo (two letters swapped, one missing or extra before the end, s/z or g/j), as may a plural `s`. Numbers and symbols must be equal, including the brackets, primes and factorials of notation.
- Only when it says no, the local chat model chosen by the user judges the answer through a JSON schema.
- Numbers of different values, and the expected answer with a negation added or removed, are wrong without asking the model.
- Without a reachable model, or when it fails or takes over 30 seconds, the text comparison decides; grading never fails because of the model.
- Embedding similarity is not used: it scores opposite terms close together.

## Consequences

- A synonym or paraphrase is accepted only while local AI is available.
- A wrong answer can take a few seconds to be marked, while the model reads it, and the model can misjudge. The checked question always shows the expected answer.
