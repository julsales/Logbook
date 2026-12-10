# 0062. Generating a quiz asks which question type to write

- Status: Accepted
- Date: 2026-12-08

## Context

[0052](0052-a-quiz-is-a-saved-artifact-of-its-note.md) generated every general quiz with a mix of multiple-choice and typed questions. Julia asked for both types as options, multiple choice by default, and for the quiz list to say which type each quiz has (LOG-70).

## Decision

- Creating a quiz with AI asks which type to write: multiple choice, selected by default, or open answer. The model writes 8 questions of that type.
- The note chat's Generate quiz and its quiz commands ask the same and make the same draft, whose preview shows no answers. Selected text is then the source of the questions.
- The quiz list tags each quiz with the types of the questions it has; a quiz with both carries both tags.
- The tags come from the questions, so quizzes made before keep working with no migration. ENEM quizzes stay multiple choice, and a quiz written by hand may still mix types.

## Consequences

- A generated quiz is no longer mixed. Creating one takes one more click.
