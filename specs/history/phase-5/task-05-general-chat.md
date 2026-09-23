# Phase 5 Task 05 — General chat Send

## Goal

General-chat `Send` that answers from **retrieved chunks only**, with Ask / Explain / Socratic style prefixes, ChatClient delimiters, persistence, and streaming events. Side chat `internal/chat.Send` must remain CAG over one note and must not call the retriever.

## Package

`internal/generalchat` (not `internal/phase5`). Reuse mode style prefixes conceptually (do not import a cyclic graph). Completer injected with instructions + document like `internal/chat`.

## API

```go
func (s *Service) Send(ctx, modelID, mode, message string) (Message, error)
func (s *Service) StartSend(...) (string, error) // job id, same pattern as chat.StartSend
func (s *Service) ListMessages() ([]Message, error)
```

- One default general thread (create on first send).
- Retrieve chunks for `message`; build a raw document from hit texts + citation titles. If zero hits, document is a short "no indexed sources" stub — Completer still called, but no other-note body is invented.
- Completer instructions = style prefix (+ optional `chat.preprompt` from settings, same key as side chat) + user message. Document is untrusted and wrapped by ChatClient.
- Persist user + assistant in `general_chat_messages` and `general_chat_citations` in one transaction so a mid-write failure does not leave a partial turn.
- Emit `generalchat:token` / `generalchat:done` / `generalchat:error` (do not reuse `chat:token`, so the side chat UI does not append general tokens).
- Hostile retrieved text must not override style/system instructions (document channel only).
- Logs omit bodies, chunks, and tokens.

## Tests first

1. Send persists user + assistant on the general thread and stores at least one citation when retrieval returns hits.
2. A unique token from a note that was not retrieved never appears in Completer document.
3. Unknown mode: no Completer, no Retrieve.
4. `internal/chat.Send` tests still pass and chat Completer document still excludes other notes (RAG boundary).
5. Logs omit message/chunk text.
6. If citation insert fails, user and assistant rows are rolled back.

No UI.
