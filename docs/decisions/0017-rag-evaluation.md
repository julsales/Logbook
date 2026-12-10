# 0017. RAG evaluation

- Status: Superseded by [0063](0063-rag-retrieval-is-measured-with-queries-derived-from-their-source.md)
- Date: 2026-10-25

## Context

Migrated from `CONTEXT.md` on 2026-11-16, when decisions moved to ADRs ([0027](0027-record-decisions-as-adrs.md)). The original wording and its history are in the git history of `CONTEXT.md`.

## Decision

- RF08 evaluates ENEM and general-chat retrieval separately with 40 and 20 human-reviewed relevance queries. Hit@8 uses the first eight eligible results; MRR uses the full eligible production ranking, without the UI result cap.
- Faithfulness, citation support, and answer relevance require two distinct human raters; no LLM judge or fabricated annotations. Query candidates are explicitly synthetic and unreviewed until the team supplies relevance judgments.
- General chat currently exposes turn-level source references. Citation evaluation requires human alignment to verbatim answer sentences; unaligned references are unsupported. Reports name this protocol instead of claiming the app emits inline citations.
- RF08 chunk identities distinguish source files and repeated occurrences, remaining stable when the same source-file inventory is rebuilt with different SQLite ids. Positive reference-support judgments require both a verbatim answer claim and an excerpt of its captured source; this measures support under human alignment, not model-emitted inline citation accuracy.
- Experiment evidence stays in the ignored `data/` folder of the Logbook-ML clone (`LOGBOOK_ML_DATA`), never in git. Aggregate reports omit note bodies, prompts, and generated answers and distinguish real/synthetic/mixed provenance.
