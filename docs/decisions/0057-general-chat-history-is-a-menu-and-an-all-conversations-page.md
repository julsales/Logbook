# 0057. General chat history is a menu and an all conversations page

- Status: Accepted
- Date: 2026-12-08

## Context

The History list ([0041](0041-past-general-chats-can-be-reopened.md)) was a stopgap: a title and a date per conversation, with no way to find, rename or delete one. Julia found it poor and asked how other apps do it. Chat apps use a list in the sidebar, a page of all conversations with search, or a history menu on the chat panel. She chose the menu together with the page. This replaces 0041; the broader chat redesign is still planned.

## Decision

- A clock button next to New chat opens the history menu over the chat. It groups the conversations by the date of their last message (Today, Yesterday, Last 7 days, Older), latest activity first. Each row opens, renames or deletes its conversation. At the bottom, "All conversations" opens the page.
- The All conversations page lists the same conversations in the same groups, with the same actions and a search over titles and message text that ignores case and accents.
- A conversation is titled by the name the person gave it, else by its first user message (cut to 60 characters), else "Untitled". Saving an empty name goes back to the first message.
- Deleting asks for confirmation and is permanent: the messages and their citations go with the conversation. Conversations do not go to the trash ([0056](0056-deleted-notebooks-and-notes-go-to-a-trash-for-30-days.md)). Deleting the open conversation leaves a new empty one open.
- Kept from 0041: opening a conversation makes it current, with its own history and rolling summary ([0038](0038-long-general-chats-are-compacted-into-a-rolling-summary.md)); the menu lists the current one even while empty, without actions (the page leaves it out); history is disabled while a reply is generating, and switching or deleting is refused then.

## Consequences

- Old conversations can be found by what was said in them, and unwanted ones removed.
- Search reads the stored messages on each keystroke, which is enough for a local history.
