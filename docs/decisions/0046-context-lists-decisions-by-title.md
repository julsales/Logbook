# 0046. CONTEXT.md lists decisions by title

- Status: Superseded by [0055](0055-the-decision-index-is-generated-from-the-adr-files.md)
- Date: 2026-12-05

## Context

[0027](0027-record-decisions-as-adrs.md) keeps `CONTEXT.md` a short index whose size `tests/docs` checks. Each entry carried a hand-written summary, so with 45 decisions the file reached its 8,000-byte limit, and every new decision meant compressing older summaries until they lost detail. Julia chose to list the decisions by number and title instead, over raising the limit or moving the whole list to the decisions index.

## Decision

- Each decision in force appears in `CONTEXT.md` as its number, linked to the ADR, and its title, grouped by area. No summary sentence: the ADR is the only place its content is written.
- The size limit and the check that every ADR in force is listed stay as in 0027.

## Consequences

- Adding a decision is one line with its title; older entries are never rewritten to make room.
- An ADR title must say what was decided, since it is the only text the index shows.
