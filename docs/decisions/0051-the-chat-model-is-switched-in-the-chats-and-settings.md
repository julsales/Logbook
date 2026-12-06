# 0051. The chat model is switched in the chats and in Settings

- Status: Accepted
- Date: 2026-12-06

## Context

The title bar carried a chat model picker and a dot for the state of local AI.
The picker's list was too narrow there and cut every description, and the
model matters only where a conversation happens. The maintainer decided to
take it out of the title bar.

## Decision

- The title bar has no model picker and no local AI status dot: it holds the
  logo, the open notes as tabs and the theme button.
- The chat model is switched in two places only: the chip under the message
  box of the general chat and of the AI panel's chat, and Settings (AI and
  Chat).
- Whether local AI is running is said in Settings (AI and Chat), in words
  next to its dot.
- The chip's list wraps its text, marks the model in use with a check and
  "Using this", explains the amber dot in words (on the row and in a legend),
  and says why a model fits this machine ("Fits in 16 GB GPU"). The fit
  figures come from the app, which decides the fit; Settings shows the same
  line.

## Consequences

- A person on Today or in a note sees no model until they open a chat.
- The fit rule itself did not change: a model fits when its weight plus 10%
  and 0.2 GB is within the graphics memory, or within half of the system
  memory when there is no graphics card.
