# 0031. Derived question command and alternatives must agree

- Status: Accepted
- Date: 2026-11-23

## Context

In the ML pilot, a generated command ended mid-sentence ("... com a finalidade de intensificar a") while all five alternatives started with infinitive verbs. The command and the correct answer are written together and the distractors separately, and no check compared the command with the alternatives. Julia approved the fix on 2026-11-23.

## Decision

- A derived command is a complete question or a sentence ending in `:` or `...`; it is never cut mid-sentence.
- The correct answer and all distractors share the same grammatical form and complete the command with no adjustment.
- The question and distractor prompts state both rules, and the old runtime generator prompt carries the same line.
- The staged generator rejects, without calling the model, a command that ends in an article, preposition, conjunction or `que` without final punctuation.
- The verifier judges once per item whether the command and alternatives agree (`concorda_com_comando`) and rejects the item when they do not. The verdict is kept in the item signals.

## Consequences

- Items already generated (including `lote-14b`) are not regenerated or re-filtered by this decision.
- The dangling-word list is small and Portuguese-only; it catches cut commands, not every grammatical mismatch, which the verifier covers.
