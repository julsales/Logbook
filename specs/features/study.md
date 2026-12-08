# Feature Contract — Study

## Flashcards and review

- Flashcards are editable records associated with notes; users may add, edit, delete, and reorder them.
- Due-card review uses FSRS with Again/Hard/Good/Easy ratings and preserves local review history/scheduling state.
- Study in the rail opens the Study page before any review ([0049](../../docs/decisions/0049-review-advances-with-next-and-study-comes-first.md)): the number of cards due, the notebooks that hold due cards, and the first twelve cards to review with the rest counted. Start review covers every due card; a notebook covers its notes; a listed card covers its note and opens the session. A review left midway can be continued from Study while the app is open. New flashcards and Manage flashcards ask for a note and open its Flashcards tab, the first with a new card. Review due on a note's Flashcards tab reviews that note.
- A review shows one card on ruled paper, front only. A click on the card, Show answer, Space or Enter turns it; the back shows only the answer. The ratings appear after the turn with Good marked and the interval each one gives. Hard, Good and Easy only mark; Next card saves the marked rating and moves on, and reads Finish on the last card. Again is saved at once, turns the card to its front and brings it back after the other cards. Keys: 1 Again, 2–4 mark, Space or Enter Next. The session is the cards due when it starts; its end shows how many were reviewed and goes back to Study. The turn and the slide do not play under reduced motion.
- The Flashcards tab of a note shows its deck as index cards with only the front, the notebook and section of the note, and how many cards it has and how many are due. A card opens in a dialog with Front and Back, move up, move down and delete; a dashed tile adds a card. Generate opens the AI panel.
- Review history stays collapsed until opened and shows how many entries it holds. Compact flashcard delete controls are icon buttons with accessible names; the one on a card shows on hover and on keyboard focus.
- Current user-facing FSRS schedules individual flashcards. Note/topic scheduling is expansion scope.
- AI-generated flashcards remain editable and require confirmation before chat-generated drafts are persisted. In the Study tab of the AI panel each suggested card is kept or dismissed on its own, and only Keep creates the card.

## Quizzes

- Quizzes are generated practice artifacts derived from the reconciled note body or the chat selection. They do not read flashcards.
- The note panel, and chat when no selection is present, start the offline fallback from the vault file after note reconciliation. A non-empty chat selection is the quiz source instead. The fallback blanks one word from that text, skips fenced code, and keeps that blank in the prompt. The model path is the typed `propose_quiz` tool.
- Users retake/regenerate quizzes rather than editing quiz attempts as documents.
- A quiz launched from note/chat study flows must remain scoped to the intended note/selection.

## ENEM-derived questions (ML track, RF05/RF07)

- The app ships without ENEM data. Once the user downloads the ENEM model (classifier plus ENEM questions) from Settings → AI and Chat → Predictive models, a note can generate derived questions: the note text retrieves related ENEM questions through the embedding submodel, the selected local model writes three ENEM-style multiple-choice questions (five alternatives A–E, one correct) per base question in a cancellable background job (`enem:generation:done` / `enem:generation:error`), and every pair is stored with its base question id, ENEM area, model, and RF06 filter verdict (`approved`, `rejected`, or `unfiltered` while no classifier is loaded). Derived content is always synthetic.
- The app stores each derived question as its question plus the text of the correct alternative (`derived.Pair.Answer`), which is what the quiz, the flashcards and the RF06 features read; the alternatives themselves are not stored or shown yet.
- Rejected pairs never reach the quiz or the flashcard proposal. Approved and unfiltered pairs are the "Questões do ENEM" quiz source, independent of flashcards and of the note-body quiz; quiz questions keep their ENEM area.
- Derived pairs become flashcards only after the user confirms them in the flashcards tab. Each card keeps its ENEM area and base question id, is scheduled by the existing FSRS review, and its review history entries carry the area. Confirming the same pair twice does not duplicate cards. Regenerating replaces a base question's unconfirmed pairs.

## Study indicators (ML track, RF12)

- The Study page shows, per ENEM area with data, retention (share of reviews recalled), the mean FSRS retrievability of the area's cards right now, and accuracy on ENEM-derived quiz questions, each with its count. Areas follow exam order; cards and quiz questions without an area are not shown.
- The same panel reports the FSRS log loss against a constant prediction: the review log is replayed in temporal order, FSRS predicts recall before each repeated review from the card state so far, and the constant predicts the recall rate of all earlier reviews. Every number is marked as real use; nothing is synthetic.

## Study artifacts

- Summaries and flashcards are editable artifacts.
- Generated practice must not silently overwrite user-edited material or review history.
- A local model may propose flashcards or quiz questions through separate typed tools within the shared study-tool contract. Neither proposal reads the other artifact.
- The UI shows generated candidates as a typed preview. Confirming flashcards or starting a generated quiz consumes the proposal atomically; a repeated confirmation/start does not duplicate rows. Dismissing the preview deletes the pending proposal. A second confirmation or start clears the preview when the proposal is already gone.
