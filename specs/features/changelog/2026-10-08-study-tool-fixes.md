# 2026-10-08 — Study-tool review fixes

Typed study proposals keep distinct items when a field contains a NUL byte. A missing proposal returns not found; confirming or starting a proposal that is already gone clears the preview instead of showing a failure. Dismissing a typed preview deletes the pending artifact. Cancelling an in-flight typed action does not persist a proposal. Eval reports rank the best measured pair and do not instruct the app to pin that model.
