# 0032. Derived questions keep the skill of their area

- Status: Accepted
- Date: 2026-11-23

## Context

Labeling the ML pilot, Julia saw generated questions drift to text interpretation in every area: Matemática and Ciências da Natureza lost the skill of the area. The prompts asked every command to be answerable by "reading and interpreting the support text", listed mostly reading skills, required a verbatim quoted passage, and described distractors as misreadings of the text. Julia approved the fix on 2026-11-23.

## Decision

- The generator prompts are chosen by the area of the base question. Matemática asks for calculation or modeling (numeric answers go through `expressao`); Ciências da Natureza asks to apply a law or concept, relate cause and effect, or interpret data; Humanas and Linguagens keep interpretation with Matriz de Referência skills. Each area has its own skills and its own typical distractors (calculation or concept errors for the exact areas).
- Alternatives are written in the generator's own words: an item whose answer or distractor shares a run of 8 or more consecutive words with the support text is rejected.
- The quoted passage (`trecho`) is required only for Humanas and Linguagens.
- The verifier judges once per item whether the command tests the skill of the area (`mantem_a_area`) and rejects the item when it only tests reading in Matemática or Ciências da Natureza.

## Consequences

- Existing generated batches (including `lote-14b`) are not regenerated.
- The 8-word limit is a constant (`copyRunWords`); it can be tuned if paraphrases are rejected too often.
- Extends [0031](0031-derived-question-command-and-alternatives-must-agree.md); the checks of 0031 still apply.
