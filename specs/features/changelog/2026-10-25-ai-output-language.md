# AI output language — 2026-10-25

Issue #104 adds a SQLite-backed bounded language setting with Auto (native Windows/macOS locale, Linux locale environment, English fallback). The approved plan gives the fixed setting precedence over chat pre-prompts while retaining the note guard. Both text completion and native study protocols use the same directive. Existing artifacts are preserved, and language-aware recommendations never replace an explicit model choice.

Language metadata cites official Qwen/Ollama/Meta model documentation and records only documented language names, without proficiency scores. Gemma's broad multilingual claim and Mistral's catalog page are not converted into invented per-language guarantees.
