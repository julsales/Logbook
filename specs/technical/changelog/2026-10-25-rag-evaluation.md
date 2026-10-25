# RF08 evaluation — 2026-10-25

Issue #122 / LOG-19 adds reproducible evaluation tooling over RF01 and the production General Chat retriever. Shared uncapped ranking paths preserve production top results and allow full-eligible-ranking MRR. Human relevance gates and corpus fingerprints prevent scoring placeholder annotations or stale corpora. Two independent CSV sheets cover answer faithfulness, source-reference support and relevance without an LLM judge.

The committed 40/20 query templates remain synthetic and unreviewed. Ollama execution, final corpus review and both human sheets remain required before claiming academic targets. Reports state the current turn-level source-reference protocol; aggregate reports contain no note bodies or model answers.
