# Feature Contract — AI and Chat

## Local AI

- Settings exposes a Context size choice (Auto, 8k, 16k, 32k, 64k tokens) stored as the workspace `ai.context` key and shows the window the selected chat model gets ([0039](../../docs/decisions/0039-the-chat-context-window-fits-the-model-and-gpu.md)).
- Settings exposes a bounded AI output language list plus Auto. The workspace SQLite `ai.language` key stores the override; Auto follows OS locale with English fallback. New requests resolve language once; existing edited artifacts are preserved.
- The fixed system directive applies to text completions, native tool calls, and schema-constrained study proposals. It overrides conflicting chat pre-prompts without changing the note guard or translating protocol/schema fields.
- Model labels in Settings (active model and downloads) distinguish documented language support from unverified support; the corner model picker does not show language fit. Recommendations prioritize documented support within the existing hardware budget; an explicit active model is retained.
- Logbook uses a local Ollama runtime and recommends compatible chat models from detected hardware/catalog metadata.
- Users can download, cancel, select, and remove supported models from the app.
- Downloading a chat model also downloads the note indexing model (`nomic-embed-text`) when it is missing, so general chat can search notes. Its progress shows after the chat model; Stop cancels it; if it fails, the chat model stays installed and an error says the indexing model can be downloaded under Note indexing.
- First-time engine/model installation is user-triggered work, not an unconditional app-start download.
- If local AI is unavailable, AI surfaces fail gracefully without breaking non-AI study workflows.
- A note keeps one saved summary, shown as a dated sheet in the note's Summaries tab, where it can be edited and deleted. A generated summary is a draft in the AI panel until the user saves it: Save stores it as the note's summary (replacing the saved one, which the panel says first) and opens the Summaries tab; Dismiss drops it; nothing is stored before that. When the note changes afterwards the saved summary only gets a notice and is never replaced by itself.
- The AI panel of a note is 340px wide and lies over the note without moving its text. Its Study tab holds the summary draft, the study actions (summarize note, summarize or explain the selection, generate flashcards) and the suggested flashcards; its Chat tab is the note chat. The message box is under both tabs, with the chat mode menu and the chat model under it; sending from Study moves to Chat. Esc closes the panel.

## Note-specific chat

- Both chats show an explicit generating assistant turn before the first token and a discoverable Stop control. The turn carries three typing dots for as long as the reply is being written, and text-shaped placeholder bars until the first words arrive. Only its status text is announced, once. A study action of the AI panel shows the same dots and bars while the model writes. Under `prefers-reduced-motion` the dots and bars are still. Start/steer submissions are guarded synchronously until their job id is known; intentional follow-up messages may still steer a generating reply.
- Stop cancels the active job through the existing operation API. A Stop requested before the job id arrives is honored when it arrives. Stale terminal events never clear a newer run. After Stop, the unsent question returns to the composer with a "stopped" notice. Leaving a chat/note does not cancel generation: the job keeps running in the background and its reply appears on return.
- Start/steer terminal events received before the start response are held until the returned job id confirms ownership. Unknown identifiers never select the pending run. Synchronous backend sends may emit id-less events; these cannot terminate an asynchronous UI generation. Completed jobs and their optimistic-message ownership are released, and abandoned scope callbacks cannot update a new note/chat instance.
- Generation controls use existing completion events; they do not imply that tokens are already delivered live by the backend. Token events are not ordered, so the UI reloads the persisted transcript when a reply finishes and ignores tokens for replies that are no longer streaming.
- Side chat answers from the active note/selection and must not silently retrieve unrelated notes.
- Note chat is a conversation too ([0040](../../docs/decisions/0040-the-note-chat-remembers-the-conversation-like-the-general-chat.md)): each reply sees the earlier messages of that note's chat and a rolling summary of older ones, with the same limits as general chat, and keeps following the name, preferences and instructions given earlier. The note or selection is sent fresh with each message. Each note keeps one chat; there is no New chat.
- Ask, Explain, and Socratic modes alter reply style without changing storage/context boundaries. With the downloadable Socratic model installed, Socratic turns use that model; without it, Socratic mode uses the selected chat model with the current Socratic instruction (ADR 0030).
- Chat may invoke study actions such as summarize/explain, draft flashcards, or start a quiz.
- Study actions may be produced through native model tool calling or schema-constrained JSON, but both protocols feed one shared validator and preview flow.
- Chat pre-prompts affect chat only.
- Note chat and general chat follow the newest streamed content. Assistant Markdown uses the same body size as user messages, and general chat uses the wider column with a stable scroll gutter.
- Sending while a reply is generating steers it in both chats. The in-flight completion is canceled. Its partial text is kept in the transcript with an `_(interrupted)_` marker. The next request carries the earlier request and the new message as instructions; the partial answer is model output, so it travels inside the delimited reference material, never in the instructions. Nothing is queued behind the canceled reply.

## General chat and retrieval

- General chat is the cross-note RAG surface over indexed note chunks.
- General chat is a conversation ([0037](../../docs/decisions/0037-general-chat-is-a-conversation-with-a-new-chat-button.md)): each reply sees the newest earlier messages of the current conversation (20 messages and 8,000 characters at an 8k window, more in larger windows) plus a rolling summary of older ones ([0038](../../docs/decisions/0038-long-general-chats-are-compacted-into-a-rolling-summary.md)), keeps following the name, preferences and instructions given earlier, answers the latest message, and answers greetings or small talk without summarizing the notes. The chat pre-prompt sits in the system message below the fixed rules and above the output language. New chat starts an empty conversation; earlier ones stay stored and are listed under History ([0041](../../docs/decisions/0041-past-general-chats-can-be-reopened.md)), newest activity first with a title from the first message and a date. Reopening one shows its transcript and continues its own history and summary. History is disabled while a reply is generating.
- Answers are grounded in retrieved context and retain citations to supporting sources. The UI shows one citation chip per source. A citation of a note has an icon and opens that note; any other source is only named.
- The general chat message box holds only the text and Send. Under it, without a box, are the mode menu (Chat, Explain, Socratic, one line each, opening upwards) and the chat model, the same two controls as the note chat. Enter sends and Shift+Enter starts a new line. History and New chat sit above the messages.
- General chat drops weak or unrelated hits (small talk scores under the floor, and messages without words are not searched), and searches short follow-ups together with the earlier questions they refer to, so it neither answers nor cites unrelated notes. The model is told the notes are search results that may be unrelated, that each note is independent, to name notes by title, and to answer questions about the conversation from the conversation.
- Supplemental Markdown/TXT/PDF knowledge-base documents may participate in general-chat retrieval without becoming ordinary editable notes.
- General RAG remains separate from note-specific side-chat context.

## Persistence boundary

AI output must never bypass confirmation when an action would persist user-facing flashcards or otherwise mutate durable study data on the user's behalf.

Protocol selection for study tools is evidence-based: reproducible local evaluations compare correctness, injection resistance, and latency for each installed compatible chat model without downloading additional weights.
