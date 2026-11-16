# 0014. Machine Learning track scope (SR1 revision)

- Status: Accepted
- Date: 2026-10-20

## Context

Migrated from `CONTEXT.md` on 2026-11-16, when decisions moved to ADRs ([0027](0027-record-decisions-as-adrs.md)). The original wording and its history are in the git history of `CONTEXT.md`.

## Decision

- The revised proposal (`docs/Logbook_Revisao_SR1.pdf` in Logbook-ML) defines the ML scope; its contract lives in Logbook-ML `docs/specs/ml-track.md`, and the course's requirements in Logbook-ML `docs/requisitos.md`.
- Front A: ENEM questions are retrieved by the embedding submodel; a local LLM generates derived questions per base question; a binary classifier over human `questao_valida` labels filters them before the quiz and flashcards.
- Front B: a Qwen3-1.7B model fine-tuned with QLoRA on role-inverted SocraticChat drives Socratic mode. Without the model, Socratic mode falls back to the current instruction ([0030](0030-socratic-mode-falls-back-to-the-current-instruction-without-the-model.md)).
- In the app, FSRS is the learner-performance signal. The student simulator, mastery estimation, a custom Smart Review model and automatic quiz adaptation are out of scope.
- ~~Bootstrap dataset, Airflow, MQTT, local API and technical dashboard are out of scope.~~ Superseded 2026-11-11 by the course's ML specification: the bootstrap dataset, Airflow, the inference API and the technical dashboard are required, and they are built in Logbook-ML, not in the app. MQTT stays out.
- Every reported ML result states whether it comes from real or synthetic data; 2024 ENEM is the single held-out test window.
