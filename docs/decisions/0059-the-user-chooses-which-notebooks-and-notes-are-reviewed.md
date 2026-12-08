# 0059. The user chooses which notebooks and notes are reviewed

- Status: Accepted
- Date: 2026-12-08

## Context

The review covered every due card of the workspace. A review could start on one notebook or one note ([0049](0049-review-advances-with-next-and-study-comes-first.md)), but nothing could be taken out of the general queue, so it piled up. Julia asked to choose what gets reviewed, with the choice easy to find, for example a place on Study where the notebooks and notes to review are selected.

## Decision

- Study has a What to review box on the page: one tick per notebook, Loose notes included, and, with the notebook opened, one per note. A note can also be ticked on its Flashcards tab.
- Everything starts ticked, so a workspace that already exists reviews what it did before.
- A note is in review only when its notebook and the note itself are. A note cannot be reviewed from a notebook that is out.
- What is out leaves the general queue: Start review, the due counts of Study, Today and the notebook page, the list of cards to review and the review of a notebook.
- Next to the number of cards due, Study says how many notebooks and notes are out.
- Review due on a note's Flashcards tab still reviews that note when it is out: asking for the note by name is a choice too.
- Cards keep their FSRS state and due date while out, and come back as they were. New cards of a note that is out are out as well.
- The choice is app metadata in SQLite. A notebook keeps it when renamed or restored from the trash; a note keeps it when moved, and is then also subject to the new notebook's choice.

## Consequences

- The queue can be narrowed without deleting cards or touching their schedule.
- A backlog builds up unseen in what is out, and arrives at once when it is ticked again.
- Study indicators and review history still cover every card.
- A review already paused keeps the cards it started with ([0049](0049-review-advances-with-next-and-study-comes-first.md)).
