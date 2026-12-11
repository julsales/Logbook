# 0022. ENEM-derived questions in the quiz and as flashcards

- Status: Accepted
- Date: 2026-11-08

## Context

Migrated from `CONTEXT.md` on 2026-11-16, when decisions moved to ADRs ([0027](0027-record-decisions-as-adrs.md)). The original wording and its history are in the git history of `CONTEXT.md`.

## Decision

- The per-note generation runs as a cancellable background job. ~~The ENEM dataset is imported in Settings~~ ([0021](0021-enem-dataset-imported-in-settings.md), superseded): the ENEM questions come inside the downloadable ENEM model ([0025](0025-ml-features-are-downloadable-predictive-models.md)).
- ~~Derived questions are a quiz source of their own ("Questões do ENEM"), independent of flashcards and of the note-body quiz.~~ Replaced by [0065](0065-enem-quizzes-are-created-only-from-create-enem-quiz.md): ENEM quizzes are created only from Create ENEM quiz, as multiple choice. Derived questions become flashcards only after explicit confirmation, keep their ENEM area and base question id, and ride the existing FSRS review so history can be read per area.
- The app consumes the RF06 filter through the `Check` contract in Logbook-ML `docs/plan.md`, using the classifier inside the downloaded ENEM model. A model file that cannot be read leaves pairs `unfiltered` and still served. `rejected` pairs are never served.
