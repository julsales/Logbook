# 0044. The app unloads the models it used on close

- Status: Accepted
- Date: 2026-12-05

## Context

When Logbook reuses an Ollama that was already running on the computer, closing the app left the models it had used loaded until their keep-alive expired (30 minutes for chat), holding GPU and RAM. Julia approved unloading them on 2026-12-02, as long as only what this app session used is unloaded (#196).

## Decision

- The app's chat client records every model it sends a request to: general and note chat, one-shot completions, study tools and embeddings.
- On close, when the app reused a running Ollama, it sends `keep_alive: 0` for each recorded model: an empty `/api/chat` for chat models and an empty `/api/embed` for `nomic-embed-text`. The requests run in parallel within 2 seconds; failures are logged and ignored.
- It never stops a system Ollama and never unloads models this session did not use. When the app started Ollama itself, it stops that process as before.
- Unload requests go only to the loopback host, through the same client as chat requests, which neither follows redirects nor uses a proxy.

## Consequences

- Closing the app frees the memory it took in a shared Ollama.
- A model another program was also using is unloaded if this session used it too; Ollama reloads it on that program's next request.
