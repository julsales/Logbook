# 0049. A review advances with Next, and Study comes first

- Status: Accepted
- Date: 2026-12-05

## Context

The flashcard review opened straight from the rail, on every due card, and moved to the next card the moment a rating was chosen: a slip of the finger scheduled a card for days. The interface redesign changes both, and the designer's notes on the Study and Review boards of the wireframe, accepted by Julia, carry the rules below.

## Decision

- Study in the rail opens the Study page, not a review. It shows how many cards are due, the notebooks that hold due cards and the first cards to review, and from it a review starts on every due card, on one notebook or on the note of one card. Exit and the end of a review come back to it.
- A review left before its last card can be continued from Study, with the cards already done still counted. This lasts while the app is open; it is not stored.
- New cards are written in the note they belong to: Study asks for the note and opens its Flashcards tab.
- A card shows only its front. A click on it, Show answer, Space or Enter turns it, and the back shows only the answer.
- The ratings appear after the turn with Good marked. Hard, Good and Easy only mark the rating; Next saves the marked one and moves on. On the last card Next reads Finish.
- Only Again brings a card back: it is saved at once, the card turns to its front and returns after the other cards of the session.
- Keys: 1 is Again, 2 to 4 mark Hard, Good and Easy, Space or Enter is Next. They never act while the reader types in a field.
- The turn and the slide of the next card do not play under reduced motion.

## Consequences

- A rating can be changed until Next is pressed, so one review is one deliberate save.
- Reviewing a notebook or a note needs the due cards of a set of notes, which the review service now lists.
- A session is the cards due when it starts; cards that fall due meanwhile wait for the next one.
