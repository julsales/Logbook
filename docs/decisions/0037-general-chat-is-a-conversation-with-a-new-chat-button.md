# 0037. General chat is a conversation, with a New chat button

- Status: Accepted
- Date: 2026-12-02

## Context

Julia reported that the Ask chat "has a memory problem": after a question about her notes she wrote "oi" and later "massa", and each time the model (llama3.2:3b) ignored the new message, summarized the notes again in English, and showed the same note as a citation six times. She also noted there is no way to start a new chat.

The cause was in how the request was built, not in the model:

- Every send was independent. No earlier message reached the model.
- The user's message came before about 6,000 characters of retrieved notes, inside one user message, so a small model answered the notes instead of the message.
- Requests went to Ollama's OpenAI-compatible endpoint, which cannot set the context window. With the server default (2048 or 4096 tokens, by version and VRAM), Ollama drops the start of a long prompt: the system prompt with the language directive, the instructions and the user's message.
- Citations are stored per retrieved chunk, and the UI showed one chip per chunk.
- There was only one general-chat thread.

A first fix sent the last 10 messages as history, with the instructions and Julia's pre-prompt still in the final user message next to the notes, and a rule to "not answer earlier questions again". In a 9-turn test chat llama3.2:3b and gemma3:4b still did not behave like a chat: they said they had not said anything when asked to summarize their last reply, forgot her name by the eighth turn, and ignored "answer in at most 10 words". Moving the fixed rules and the pre-prompt into the system message, rewording the rules, and keeping up to 20 messages fixed all three with both models.

## Decision

- General chat is a conversation. The system message holds, in order: the fixed note guard, the mode style and conversation rules, the user's chat pre-prompt under "The user's chat preferences:" (escaped like notes), and the output-language directive last, which still overrides a conflicting preference. Then come up to 20 earlier messages of the current conversation as user/assistant turns, and a final user message with the delimited retrieved notes followed by the user's latest message.
- History is the newest messages that fit: at most 20 messages and 8,000 characters in total, each message cut to 1,200 characters. With the system message and about 6,400 characters of notes this leaves room for the reply in an 8192-token context; larger windows get more history ([0039](0039-the-chat-context-window-fits-the-model-and-gpu.md)).
- The conversation rules say this is one ongoing conversation: remember the user's name, preferences and instructions from earlier turns and keep following them, use the assistant's own earlier replies when asked about them, reply to the latest message, and answer greetings and small talk briefly without summarizing the notes.
- The pre-prompt stays chat-only: summaries, study tools, note side chat and other completions do not get it in their system message. The trust boundary is the note document, which stays delimited in the user turn; the pre-prompt is the user's own text, like what they type in the chat.
- Retrieval uses the latest message; a message under 40 characters ("explica melhor isso") is searched together with the previous user message, so a follow-up finds the notes of the question it refers to.
- Text chat completions use Ollama's native `/api/chat` with `num_ctx` of at least 8192 (sized per model and GPU since [0039](0039-the-chat-context-window-fits-the-model-and-gpu.md)) and `keep_alive` 30m, so the whole prompt fits and the model stays loaded between turns. Study-tool calls (already on `/api/chat`) send the same `num_ctx` and `keep_alive`: a different `num_ctx` makes Ollama reload the model (about 2.7 s on Julia's GPU), and a missing `keep_alive` resets it to 5 minutes.
- A New chat button starts an empty conversation. Earlier conversations stay in the workspace; they are not shown and do not reach the model. There is no conversation list (since [0041](0041-past-general-chats-can-be-reopened.md), a History list reopens them).
- The UI shows one citation chip per source. Citations are still stored per chunk, which the RAG evaluation needs.
- The RAG evaluation starts a new conversation for every case, so cases do not see each other.
- The output language rule ([0016](0016-ai-output-language.md)) does not change: Auto follows the OS locale. Julia chose to keep it and set Portuguese in Settings.

## Consequences

- Follow-up questions work, and the prompt grows with up to ten earlier exchanges, bounded by the character budget.
- Ollama reuses the longest unchanged prefix of the prompt. The system message (rules and pre-prompt included) is now that prefix and is cached between turns; the history after it is reprocessed when the window slides, and the retrieved notes change every message. Measured on Julia's GPU: about 8 ms for a fully cached prompt and 170 ms for 1,400 tokens uncached.
- A context of 8192 tokens or more uses more memory than Ollama's default; every catalog model supports it.
- Note side chat is still one request per message; giving it memory is separate work.
