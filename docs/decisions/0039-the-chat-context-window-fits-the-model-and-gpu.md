# 0039. The chat context window fits the model and the GPU

- Status: Accepted
- Date: 2026-12-02

## Context

[0037](0037-general-chat-is-a-conversation-with-a-new-chat-button.md) set `num_ctx` to a fixed 8192 tokens. Julia found it far too small: catalog models support 32k to 128k tokens, and a 6 to 16 GB GPU has room for much more than 8k next to a 2 to 5 GB model. Ollama's own default is 4096 tokens (more only on GPUs with 24 GB or more).

The memory a window costs is the KV cache: at Ollama's default f16 cache, 2 (K and V) x layers x KV heads x head size x 2 bytes per token. For llama3.2:3b that is about 112 KiB per token: 1.75 GiB at 16k and 3.5 GiB at 32k.

## Decision

- Auto (the default) picks the largest of 8k, 16k and 32k tokens that the model supports and whose KV cache fits in GPU memory after the model weights and 1 GB of headroom. Without a GPU it uses half of system RAM the same way and stops at 16k, since prompt processing on CPU is slow. Unknown models (such as the downloaded Socratic model) and machines without a reading get 8k.
- Examples: llama3.2:3b and qwen3:4b get 16k on a 6 GB GPU and 32k on 8 GB or more; qwen3:8b on 6 GB stays at 8k.
- Settings has a Context size choice: Auto, 8k, 16k, 32k or 64k, stored per workspace (`ai.context`). A fixed choice is capped by what the model supports. The card shows the window the selected chat model gets.
- Every request to a model, chats and study tools alike, sends the same window, so Ollama never reloads the model between them.
- General-chat history grows with the window ([0038](0038-long-general-chats-are-compacted-into-a-rolling-summary.md)): at 8k, 20 messages and 8,000 characters; above it, about 3 characters per extra token, up to 60 messages and 40,000 characters, with two fifths of the messages kept verbatim at compaction.
- Hardware is probed once per app run.

## Consequences

- Longer chats fit before compaction, and long notes or replies are not cut.
- Larger windows reserve more GPU memory while the model is loaded. Setting `OLLAMA_FLASH_ATTENTION=1` and `OLLAMA_KV_CACHE_TYPE=q8_0` for Ollama roughly halves the KV cache with very small precision loss (Ollama FAQ); the estimate above does not assume it.
- The KV sizes come from each model's published configuration and are estimates; a model that spills to CPU still runs, more slowly.
