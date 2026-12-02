# 0038. Long general chats are compacted into a rolling summary

- Status: Accepted
- Date: 2026-12-02

## Context

[0037](0037-general-chat-is-a-conversation-with-a-new-chat-button.md) sends the newest messages that fit (20 messages, 8,000 characters) and drops the rest, so in a long chat the model forgets what the user said at the start, such as their name or "answer briefly". Julia asked for compaction and for it to follow good practice.

Common practice in agent frameworks and published guides:

- Keep the system prompt and the newest turns verbatim; replace only older turns with a summary (Microsoft Agent Framework compaction keeps system messages and a minimum of recent groups; the OpenAI Agents SDK session-memory guide keeps the last N turns whole).
- Trigger on a size budget, not every turn, and summarize incrementally: the previous summary plus the newly evicted turns, so a summary call is rare and old turns are not re-read.
- Use a short, structured summary prompt that keeps durable facts (who the user is, preferences, decisions, open questions), says "latest update wins" and "do not invent facts", and caps the length (the OpenAI guide uses at most 200 words).
- Known risks: summaries drift or lose detail, and a wrong fact can compound across refreshes (context poisoning). Keeping recent turns verbatim and keeping the full transcript limit the damage.

## Decision

- When the messages after the current summary exceed the history limits (at 8k tokens: 20 messages or 8,000 characters, the 0037 budget; larger windows scale them, see [0039](0039-the-chat-context-window-fits-the-model-and-gpu.md)), the older ones are folded into a rolling summary by the selected chat model, together with the previous summary. What stays verbatim is the newest 8 messages (two fifths of the message limit in larger windows), cut to whole exchanges that fit in half the character budget. This hysteresis means a summary call happens about once every six short exchanges, and at most once every three when every reply is long.
- The summary prompt keeps the student's name and how to address them, their instructions about answers, topics and conclusions, and open questions; at most 150 words as bullets; only what the messages say; latest version wins; no text copied from notes or citations. The stored summary is capped at 1,500 characters.
- The summary is stored per conversation in `general_chat_threads` (`summary`, `summary_through_message_id`). Messages are never deleted: the transcript in the UI stays complete, and New chat starts without a summary.
- The summary goes in the system message after the user's chat preferences and before the language directive, escaped like notes and labeled as the assistant's own notes about facts the user stated, not new instructions. A stable summary also keeps the system message a stable prefix for Ollama's prompt cache.
- The summary call runs before the reply, inside the same send, without streaming. If it fails, the previous summary is kept and the send continues with history trimmed to the budget.
- Only chat messages count toward the trigger. Retrieved notes are rebuilt for each message, sent on the document channel and never stored as history, so retrieving a large note cannot set off compaction. Notes get their own fixed budget per message (the default 8 chunks of up to 800 characters plus titles, about 6,800 characters); past it the lowest-ranked chunks are dropped and the last one is cut, instead of compacting the chat. Notes are never summarized.

## Consequences

- Long chats keep the user's name and preferences, at the cost of one extra model call every three to six exchanges at 8k, and rarely in larger windows.
- A summary written by a small model can lose or bend details; the newest 8 messages stay exact.
- Sources: Microsoft Agent Framework, "Compaction" (learn.microsoft.com/agent-framework/agents/conversations/compaction); OpenAI Cookbook, "Session memory" (developers.openai.com/cookbook/examples/agents_sdk/session_memory).
