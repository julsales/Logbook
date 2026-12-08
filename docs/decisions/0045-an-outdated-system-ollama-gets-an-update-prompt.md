# 0045. An outdated system Ollama gets an update prompt

- Status: Accepted
- Date: 2026-12-05

## Context

Logbook reuses an Ollama that is already running on the computer, but never checked its version, so an old one failed on newer models and features with no explanation (#198). Julia decided on 2026-12-02 to keep reusing the system Ollama and to ask the user to update an outdated one, rather than switching silently to the bundled Ollama.

## Decision

- When the app reuses a running Ollama, it reads `/api/version` from the loopback host, through the client that neither follows redirects nor uses a proxy, and compares it with the minimum 0.6.7: `/api/embed` and `num_ctx`/`keep_alive` need 0.3, structured outputs 0.5.0, gemma3 0.6.0 and the qwen3 family 0.6.7. A pre-release of a version counts as older than that version.
- If it is older, the app keeps using it and shows a dismissible dialog with the found and needed versions and an "Update Ollama" button that opens https://ollama.com/download. "Not now" hides it until the next start.
- No check runs when the app started its own Ollama. An unreadable or unparsable version, and the `0.0.0` that an Ollama built from source reports, count as unknown: logged, no dialog.
- Any start that reuses an outdated Ollama, at app startup or later for a model download, tells the UI once per version, and a late status reply never hides a warning already shown.

## Consequences

- Users with an old system Ollama learn why models fail and how to fix it; the app never replaces their Ollama.
- The minimum must be raised when the app starts relying on a newer Ollama feature or model family.
