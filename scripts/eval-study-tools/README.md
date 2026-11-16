# Local study-tool evaluation

This runner is opt-in. It contacts only an already-running Ollama instance on
literal `127.0.0.1`, evaluates every installed allowlisted chat model that fits the detected hardware budget, and
never pulls weights. Embedding-only models are reported as skipped.

```bash
go run ./scripts/eval-study-tools \
  -output-dir ./scripts/eval-study-tools/results \
  -repetitions 3
```

Reports are versioned in `scripts/eval-study-tools/results/`: they decide which
AI models stay in Logbook. The output directory receives `study-tool-eval.json` and
`study-tool-eval.md`. Each installed model receives one discarded warm-up
request before measured runs; reported wall latency excludes that warm-up and
its initial model load. Measured transport order is counterbalanced across the
fixture/repetition sequence. Reports contain model/transport/status,
deterministic fixture scores, latency, Ollama timing, and token counts; they do
not contain fixture notes, prompts, generated responses, or tool arguments.
The evaluator is not part of the ordinary Go test suite and does not run during
app startup.

Installed models outside the catalog memory budget are reported as
`hardware_incompatible` and receive no warm-up or measured requests. CPU-only
machines use the existing RAM budget; no compatible models means no requests.
Reports separate the global protocol recommendation (all evaluated models)
from the best individual model/protocol pair. Both rank by pass rate, then
median wall latency.
