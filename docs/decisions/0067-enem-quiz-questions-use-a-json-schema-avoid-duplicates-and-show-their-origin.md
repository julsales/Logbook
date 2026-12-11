# 0067. ENEM quiz questions use a JSON schema, avoid duplicates and show their origin

- Status: Accepted
- Date: 2026-12-10

## Context

Testing ENEM quiz generation with smaller local models such as `gemma3:4b`, every reply came back in an unreadable format (writing the five alternatives as a single string instead of a list), so every generation silently fell back to the original ENEM questions. The user had no way to tell whether a question was generated or an original fallback, and drafts had no protection against questions repeated word for word. The maintainer decided to constrain ENEM generation to a JSON schema, drop word-for-word duplicates, and label each ENEM question with its origin.

## Decision

- ENEM sibling-question generation sends Ollama a JSON schema requiring exactly three questions, each with five alternatives and an answer key from A to E.
- Generated quiz drafts drop questions repeated word for word (ignoring case, spacing and punctuation), keeping the first. A derived ENEM candidate that repeats its base question word for word does not count as generated: another passing candidate wins, or the original ENEM question is served as fallback.
- Each ENEM quiz question records its origin (`enem` for an original ENEM question, `generated` for a model-written one) across draft, saved quiz, edits and attempts, and the UI labels it ("Original ENEM" / "Generated" in English, "Original do ENEM" / "Gerada" in Brazilian Portuguese) in the draft preview, while answering, in results and in the editor.

## Consequences

- Small local models produce readable ENEM questions instead of falling back on format errors. Because the RF06 classifier was trained on unconstrained output, its behavior on schema-constrained generations should be monitored in Logbook-ML.
- Students can always tell an original ENEM fallback from a newly generated question.
