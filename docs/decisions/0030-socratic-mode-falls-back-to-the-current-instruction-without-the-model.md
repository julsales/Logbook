# 0030. Socratic mode falls back to the current instruction without the model

- Status: Accepted
- Date: 2026-11-16

## Context

[0025](0025-ml-features-are-downloadable-predictive-models.md) wrote that downloading the Socratic model is what turns Socratic mode on, replacing the fallback of [0013](0013-socratic-mode-falls-back-to-the-current-instruction.md). Julia corrected this on 2026-11-16: Socratic mode keeps a plan B, which is what the app does today.

## Decision

- With the Socratic model downloaded, Socratic turns in note chat and general chat use the fine-tuned Socratic model. Ask and Explain keep the selected chat model.
- Without it, Socratic mode stays available and uses the selected chat model with the current Socratic instruction. This is the plan B, and the same condition RF10 measures as "without".
- This replaces the Socratic-mode bullet of 0025. The rest of 0025 stands.

## Consequences

- On 2026-11-16 the app code still follows the old wording: `socratic.ChatModel` returns `ErrModelMissing` without the model, and the note chat and general chat disable the Socratic button. The code has to change to match this decision.
