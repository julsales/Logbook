# Feature Contract — Study

## Flashcards and review

- Flashcards are editable records associated with notes; users may add, edit, delete, and reorder them.
- Due-card review uses FSRS with Again/Hard/Good/Easy ratings and preserves local review history/scheduling state.
- Review history stays collapsed until opened and shows how many entries it holds. Compact flashcard delete controls are icon buttons with accessible names.
- Current user-facing FSRS schedules individual flashcards. Note/topic scheduling is expansion scope.
- AI-generated flashcards remain editable and require confirmation before chat-generated drafts are persisted.

## Quizzes

- Quizzes are generated practice artifacts derived from the reconciled note body or the chat selection. They do not read flashcards.
- The note panel, and chat when no selection is present, start the offline fallback from the vault file after note reconciliation. A non-empty chat selection is the quiz source instead. The fallback blanks one word from that text, skips fenced code, and keeps that blank in the prompt. The model path is the typed `propose_quiz` tool.
- Users retake/regenerate quizzes rather than editing quiz attempts as documents.
- A quiz launched from note/chat study flows must remain scoped to the intended note/selection.

## Study artifacts

- Summaries and flashcards are editable artifacts.
- Generated practice must not silently overwrite user-edited material or review history.
- A local model may propose flashcards or quiz questions through separate typed tools within the shared study-tool contract. Neither proposal reads the other artifact.
- The UI shows generated candidates as a typed preview. Confirming flashcards or starting a generated quiz consumes the proposal atomically; a repeated confirmation/start does not duplicate rows. Dismissing the preview deletes the pending proposal. A second confirmation or start clears the preview when the proposal is already gone.
