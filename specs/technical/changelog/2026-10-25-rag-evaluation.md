# RF08 evaluation — 2026-10-25

Issue #122 / LOG-19 adds reproducible evaluation tooling over RF01 and the production General Chat retriever. Shared uncapped ranking paths preserve production top results and allow full-eligible-ranking MRR. Human relevance gates and corpus fingerprints prevent scoring placeholder annotations or stale corpora. Two independent CSV sheets cover answer faithfulness, source-reference support and relevance without an LLM judge.

The committed 40/20 query templates remain synthetic and unreviewed. Ollama execution, final corpus review and both human sheets remain required before claiming academic targets. Reports state the current turn-level source-reference protocol; aggregate reports contain no note bodies or model answers.

Review corrections replace title/text-only chunk identities with versioned identities of the managed relative source path and chunk occurrence as well as kind/title/text. This separates duplicate documents and repeated paragraphs while preserving identity across reconstruction of the same file inventory with different database ids. Retrieved rankings and displayed references resolve through that frozen inventory.

`turn-reference-human-alignment-v2` requires each positive reference judgment to quote both an answer claim and its captured source evidence. It rejects duplicate/uncaptured references and records retrieved, displayed and human-aligned counts separately. This is a human-aligned reference-support metric; it cannot demonstrate model-emitted inline citation accuracy or claim coverage. New protocol runs and independent sheets are required; earlier evidence is retained unchanged.
