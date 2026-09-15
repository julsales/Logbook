# Technical Contract Index

Current technical contracts are split so agents can load only the relevant architecture context:

- [`architecture.md`](architecture.md) — stack, repository boundaries, async work, testing/design ownership.
- [`storage-filesystem.md`](storage-filesystem.md) — Markdown/SQLite authority, migrations, path/file safety.
- [`local-ai.md`](local-ai.md) — managed Ollama runtime, models, downloads and hardware selection.
- [`chat-rag.md`](chat-rag.md) — side/general chat boundaries, embeddings, retrieval and citations.
- [`security.md`](security.md) — trust boundaries, logging/content/AI safety.
- [`packaging.md`](packaging.md) — AppImage, NSIS and release constraints.

Use [`../README.md`](../README.md) as the router. This file remains a compatibility target for historical links and should stay small.
