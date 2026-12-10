# Business Rules — Study

- AI flashcard generation normally produces a bounded set appropriate to the note; the established default contract is 3–10 cards per generation request unless a focused UI/feature decision changes it.
- Users may add, edit, delete, and reorder flashcards.
- Leaving a notebook or note out of review hides its cards from the general queue and never changes or deletes their schedule or history.
- Current FSRS scheduling is card-level. Note/topic scheduling is a separate expansion layer, not an excuse to create hidden additional flashcards.
- A quiz is a saved, editable artifact of its note; an attempt is its practice record and is never edited.
- Quiz questions come from the note body, the current selection, or a confirmed model proposal. They are not copied from flashcards.
- Chat may invoke flashcard generation, quiz start, summarization, and explanation from Ask/Explain/Socratic modes when scope is clear.
- Chat-generated flashcards require user confirmation before persistence.
- AI-generated quizzes are drafts until the user confirms them; the preview never shows the answers, and dismissing deletes the draft.
- A generated study proposal is single-use: retrying an already consumed proposal must not create duplicate flashcards, attempts, or questions.
- Any future note/topic spaced-repetition update should be driven by active-recall flows, not passive reading alone.
- If future quiz/Socratic performance suggests a note-level rating, the user confirms the final Again/Hard/Good/Easy rating before scheduling state changes.
