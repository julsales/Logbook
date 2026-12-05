# 0042. The embedding model downloads with the chat model

- Status: Accepted
- Date: 2026-12-02

## Context

General chat retrieves notes with the embedding model `nomic-embed-text`, and note indexing ([0035](0035-notes-are-indexed-incrementally-in-the-background.md)) needs it too. It was only downloaded when the user clicked it under Settings > AI > Note indexing, so after downloading a chat model every general chat message failed at retrieval ("embed query") and indexing waited. Julia chose to download it together with the chat model, over a separate prompt or a download on the first chat message (LOG-60).

## Decision

- Downloading any model other than `nomic-embed-text` also downloads `nomic-embed-text` when it is not installed: the chat model first, then the embedding model, in the same job with the same cancel.
- The chat model counts as installed as soon as its download ends. If the embedding download fails, the chat model stays installed and the error names the embedding model and points to Note indexing.
- Settings follows the job to the embedding row (opening More models if needed), with its progress and Stop.
- Nothing extra is downloaded when the embedding model is installed, when it is the model being downloaded, or when the installed list cannot be read.

## Consequences

- General chat and note indexing work after the first chat model download, at the cost of about 274 MB more on that download.
