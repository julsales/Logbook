# Background process windows — 2026-09-15

Logbook runs Ollama server, model-pull, and hardware-probe commands in the background. On Windows these child processes must use native no-window process attributes so loading or downloading a model does not flash temporary terminal windows.
