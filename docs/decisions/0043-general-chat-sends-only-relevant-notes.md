# 0043. General chat sends only relevant notes

- Status: Accepted
- Date: 2026-12-05

## Context

Julia reported that general chat answered small talk ("kkkk", "massa") and short follow-ups ("tem ctz?") with unrelated notes, cited them, and drew odd connections between notes that had nothing in common (#194). Retrieval kept every hit with a positive score, so the top 8 chunks were always sent; a short follow-up was searched only with the previous message; `nomic-embed-text` ran without its task prefixes; and the prompt spoke of a single note.

A calibration on prefixed `nomic-embed-text` with Portuguese study notes scored relevant chunks 0.57-0.79, small talk 0.45-0.49 and the best hits of off-topic questions 0.60-0.65. On 2026-12-05 Julia decided to keep that cutoff as the only small-talk handling, with no separate detector.

## Decision

- A retrieved chunk is sent and cited only when its score is at least 0.60 and within 0.10 of the best hit. With none left, the "no sources" document is sent and nothing is cited. Off-topic questions overlap relevant scores, so the prompt also tells the model to ignore unrelated notes.
- There is no small-talk word list. Every message with letters or digits is searched, and small talk falls under the floor; only a message without letters or digits (emoji, punctuation) skips the search.
- ~~A message under 40 characters is searched together with up to three earlier user messages, oldest first, stopping at the first one of at least 40 characters (the question it follows up) or once the text reaches 40 characters.~~ Superseded 2026-12-08 by [0058](0058-a-short-follow-up-is-searched-with-the-reply-it-answers.md): the follow-up is also searched with the assistant's latest reply.
- RAG embeds chunks as `search_document: <text>` and queries as `search_query: <text>` and stores the vectors under the index key `nomic-embed-text#search-v1`, so existing workspaces re-embed in the background. The ENEM and other ML embeddings are unchanged, since the trained models depend on them.
- Each source is a numbered block ("Note N: <title>") with its chunks grouped. The rules say the notes are search results that may be unrelated, that each note is independent and is not combined with another unless the user asks or the notes say so, that notes are named by title, and that questions about the conversation itself are answered from the conversation.
- The final user turn opens with the latest message and repeats it after the notes with a one-sentence reminder, which matters for models without a system role such as Gemma.

## Alternatives considered

- A hardcoded list of small-talk phrases and laughter patterns: rejected. It was brittle and Julia judged it a poor approach; the cutoff already drops small talk.
- An embedding classifier over a small labeled set of small-talk and study examples: not adopted now; kept as the fallback if small talk slips past the cutoff in real use.

## Consequences

- Small talk and off-topic questions get fewer or no notes and no citations; a follow-up keeps its topic.
- Until a workspace finishes re-embedding, general chat finds no notes.
- The calibration used a small synthetic set; the limits may need tuning on real notes.
