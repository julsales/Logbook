# Business Rules — AI

## Runtime and models

- Local Ollama is the primary current AI backend.
- Hardware detection recommends compatible models; the user chooses/downloads the model through the app.
- `nomic-embed-text` is embedding infrastructure, not a selectable chat model.
- Missing/unavailable local AI disables AI features gracefully without breaking the rest of the app.

## Generation and chat scope

- Fixed generation/safety behavior is not user-editable.
- Chat pre-prompts are scoped to chat only; they do not alter summaries, flashcards, quizzes, or safety instructions.
- Side chat is grounded in the active note/selection.
- General chat uses RAG over indexed notes plus approved supplemental knowledge-base documents and preserves citations.
- Supplemental KB documents participate in general RAG only; they do not automatically become ordinary notes.
- Ask, Explain, and Socratic are interaction styles, not different storage/context systems.
- Flashcard/quiz/summarize/explain are chat-invoked study actions, not chat modes.
- Persisting chat-generated flashcards requires user confirmation.
- Tool calling and schema-constrained output are interchangeable transport strategies for one allowlisted study-artifact contract; neither may bypass shared validation or confirmation.
- The preferred transport is chosen from repeatable evaluations across installed compatible local chat models. Evaluation reports retain aggregate status/timing/token metrics, not private inputs or raw outputs.
