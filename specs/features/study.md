# Feature Contract — Study

## Flashcards and review

- Flashcards are editable records associated with notes; users may add, edit, delete, and reorder them.
- Due-card review uses FSRS with Again/Hard/Good/Easy ratings and preserves local review history/scheduling state.
- Current user-facing FSRS schedules individual flashcards. Note/topic scheduling is expansion scope.
- AI-generated flashcards remain editable and require confirmation before chat-generated drafts are persisted.

## Quizzes

- Quizzes are generated practice artifacts derived from the note body or selection. They do not read flashcards.
- The note panel starts the named offline note-body fallback. It blanks one word from the note text, skips fenced code, and keeps that blank in the prompt. The model path is the typed `propose_quiz` tool.
- Users retake/regenerate quizzes rather than editing quiz attempts as documents.
- A quiz launched from note/chat study flows must remain scoped to the intended note/selection.

## Study artifacts

- Summaries and flashcards are editable artifacts.
- Generated practice must not silently overwrite user-edited material or review history.
- A local model may propose flashcards or quiz questions through separate typed tools. Neither proposal reads the other artifact.
- The UI shows generated candidates as a typed preview. Confirming flashcards or starting a generated quiz consumes the proposal atomically; a repeated confirmation/start does not duplicate rows.
