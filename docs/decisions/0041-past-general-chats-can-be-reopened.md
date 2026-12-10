# 0041. Past general chats can be reopened

- Status: Superseded by [0057](0057-general-chat-history-is-a-menu-and-an-all-conversations-page.md)
- Date: 2026-12-02

## Context

New chat ([0037](0037-general-chat-is-a-conversation-with-a-new-chat-button.md)) starts an empty conversation and hides the earlier ones: they stay stored but cannot be seen or continued, and 0037 said there is no conversation list. Julia asked for a history of general chat conversations that she can reopen (LOG-58). A full redesign of the chat UI is planned, so this adds only a minimal list.

## Decision

- A History button next to New chat lists the conversations that have messages, latest activity first, plus the current one while it is still empty. Each shows a title (its first user message on one line, cut to 60 characters, or "Untitled") and the date of its last message.
- Clicking one reopens it: it becomes the current conversation, its transcript shows, and new messages continue with its own history and rolling summary ([0038](0038-long-general-chats-are-compacted-into-a-rolling-summary.md)). New chat still starts an empty conversation.
- The current conversation is the one opened or created last (`general_chat_threads.opened_order`, migration 011). Threads from before the migration all have order 0, so the newest one stays current, as before.
- Switching conversations is refused while a reply is generating, like New chat, and the History button is disabled then.
- Conversations cannot be renamed or deleted yet.

## Consequences

- Earlier conversations are no longer lost from view, and reopening one keeps its memory.
- The list is a stopgap UI, expected to be replaced by the planned chat redesign.
