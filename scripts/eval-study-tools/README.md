# Local study-tool evaluation

This runner is opt-in. It contacts only an already-running Ollama instance on
literal `127.0.0.1`, evaluates every installed allowlisted chat model, and
never pulls weights. Embedding-only models are reported as skipped.

```bash
go run ./scripts/eval-study-tools \
  -output-dir ./tmp/study-tool-eval \
  -repetitions 3
```

The output directory receives `study-tool-eval.json` and
`study-tool-eval.md`. Each installed model receives one discarded warm-up
request before measured runs; reported wall latency excludes that warm-up and
its initial model load. Measured transport order is counterbalanced across the
fixture/repetition sequence. Reports contain model/transport/status,
deterministic fixture scores, latency, Ollama timing, and token counts; they do
not contain fixture notes, prompts, generated responses, or tool arguments.
The evaluator is not part of the ordinary Go test suite and does not run during
app startup.
