# 2026-11-08 — Retention, retrievability and quiz accuracy per ENEM area

> The package is now `internal/ml/studystats` ([ADR 0025](../../../docs/decisions/0025-ml-features-are-downloadable-predictive-models.md)).

LOG-23 (RF12) adds `internal/studystats`: per ENEM area it counts flashcard reviews recalled (retention), averages the current FSRS retrievability of the area's cards, and scores answered ENEM quiz questions (accuracy). It also replays every flashcard review in temporal order, predicting recall before each repeated review with FSRS and with a constant equal to the recall rate so far, and reports both log losses. The study view shows the panel when there are no cards due and after a session. Everything is computed from the student's real reviews and quiz answers; the acceptance criterion (FSRS log loss below the constant) has to be read off real use, the code only measures it.
