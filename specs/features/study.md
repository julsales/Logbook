# Feature Contract — Study

## Flashcards and review

- Flashcards are editable records associated with notes; users may add, edit, delete, and reorder them.
- Due-card review uses FSRS with Again/Hard/Good/Easy ratings and preserves local review history/scheduling state.
- Review history stays collapsed until opened and shows how many entries it holds. Compact flashcard delete controls are icon buttons with accessible names.
- Current user-facing FSRS schedules individual flashcards. Note/topic scheduling is expansion scope.
- AI-generated flashcards remain editable and require confirmation before chat-generated drafts are persisted.

## Quizzes

- Quizzes are generated practice artifacts derived from study content.
- Users retake/regenerate quizzes rather than editing quiz attempts as documents.
- A quiz launched from note/chat study flows must remain scoped to the intended note/selection.

## Study artifacts

- Summaries and flashcards are editable artifacts.
- Generated practice must not silently overwrite user-edited material or review history.
