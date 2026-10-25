# AI output language — 2026-10-25

Issue #104 adds a SQLite-backed bounded language setting with Auto (native Windows/macOS locale, Linux locale environment, English fallback). The approved plan gives the fixed setting precedence over chat pre-prompts while retaining the note guard. Both text completion and native study protocols use the same directive. Existing artifacts are preserved, and language-aware recommendations never replace an explicit model choice.

Language metadata cites official Qwen/Ollama/Meta model documentation and records only documented language names, without proficiency scores. Gemma's broad multilingual claim and Mistral's catalog page are not converted into invented per-language guarantees.

Review validation found that the picker and download list marked the fallback model compatible even when no model fit the memory budget. The fallback recommendation is preserved, but its compatibility now reflects the actual hardware check. Regression coverage includes Portuguese/Japanese guidance with insufficient or unavailable memory, a full close/reopen of two workspaces through the application API, preservation of explicit model selection, and language changes on subsequent requests without losing document escaping or reply guard filtering.

Deterministic request tests establish the language directive and safety/protocol contracts, not actual model obedience. A local Ollama executable is installed, but the loopback service was unavailable during this review; Portuguese/English model smoke tests remain pending. Native Windows/macOS locale adapters and Linux locale precedence were inspected; only the Windows host was available for execution.
