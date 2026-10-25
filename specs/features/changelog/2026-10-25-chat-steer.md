# 2026-10-25 — Chat steer mode

Issue #92 (Linear LOG-6) asks for a way to redirect the model while it is answering. Before this change, general chat blocked a second send until the reply finished, and side chat queued another completion behind it.

Chat completions now stream from Ollama, so the partial text is available when a request is canceled. A send during generation calls `SteerChat`/`SteerGeneralChat`. That cancels the in-flight run, persists its partial reply with an `_(interrupted)_` marker, and starts a new run whose instructions carry the earlier request, the partial reply and the new message. If the earlier job has already finished, the steer call behaves like a normal send.
