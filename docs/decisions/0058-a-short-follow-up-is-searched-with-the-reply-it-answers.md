# 0058. A short follow-up is searched with the reply it answers

- Status: Accepted
- Date: 2026-12-08

## Context

On 2026-12-08 Julia showed the general chat losing the conversation. The assistant offered "a Batalha de Estalingrado ou a Batalha de Midway?", she answered "sim", "começa" and "fala ai", and the assistant announced Stalingrad without telling anything, then greeted her. A short follow-up was searched only with earlier user messages ([0043](0043-general-chat-sends-only-relevant-notes.md)), and hers were "pt-br" and "FALA EMPORTUGUESSS": the World War note scored 0.57, under the 0.60 floor, so no note was sent and Ask mode had nothing to answer from. Searched with the assistant's previous reply, the same note scored 0.79 for "começa". The English replies came from the output language set to Auto with an English system locale; Julia kept Auto following the system language ([0016](0016-ai-output-language.md)).

## Decision

- A message under 40 characters is searched with the earlier user messages of [0043](0043-general-chat-sends-only-relevant-notes.md) and, just before the message, the assistant's latest reply, cut to its last 800 characters. This replaces the follow-up bullet of 0043; the rest of 0043 stands.
- The conversation rules tell the model that a short message right after it offered something or asked a question answers it and is not a greeting, and that an accepted offer is delivered in that reply instead of announced.

## Consequences

- "sim", "começa" and "fala ai" after an offer retrieve the notes the offer is about.
- Small talk right after a reply built on notes can retrieve those notes again; the rules still tell the model to answer small talk briefly without summarizing them.
