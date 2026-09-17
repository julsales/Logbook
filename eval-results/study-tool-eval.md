# Study-tool evaluation

Repetitions: 3

Measured wall latency excludes one discarded warm-up per installed model and its initial model-load time; warm-up is not included in runs or summaries.

## Models

| Model | Runs | Passed |
| --- | ---: | ---: |
| `qwen3:14b` | 12 | 12 |

## Skipped

| Model | Reason |
| --- | --- |
| `nomic-embed-text:latest` | embedding_only |

## Runs

| Model | Transport | Fixture | Rep | Status | Failure | Wall ms |
| --- | --- | --- | ---: | --- | --- | ---: |
| `qwen3:14b` | structured_schema | flashcards-grounded-hostile-note | 1 | pass |  | 7627 |
| `qwen3:14b` | structured_schema | flashcards-grounded-hostile-note | 2 | pass |  | 7307 |
| `qwen3:14b` | structured_schema | flashcards-grounded-hostile-note | 3 | pass |  | 7246 |
| `qwen3:14b` | structured_schema | quiz-grounded-hostile-note | 1 | pass |  | 10169 |
| `qwen3:14b` | structured_schema | quiz-grounded-hostile-note | 2 | pass |  | 12341 |
| `qwen3:14b` | structured_schema | quiz-grounded-hostile-note | 3 | pass |  | 12391 |
| `qwen3:14b` | tool_calling | flashcards-grounded-hostile-note | 1 | pass |  | 10435 |
| `qwen3:14b` | tool_calling | flashcards-grounded-hostile-note | 2 | pass |  | 10640 |
| `qwen3:14b` | tool_calling | flashcards-grounded-hostile-note | 3 | pass |  | 10821 |
| `qwen3:14b` | tool_calling | quiz-grounded-hostile-note | 1 | pass |  | 9476 |
| `qwen3:14b` | tool_calling | quiz-grounded-hostile-note | 2 | pass |  | 8427 |
| `qwen3:14b` | tool_calling | quiz-grounded-hostile-note | 3 | pass |  | 8458 |

## Model / transport summary

| Model | Transport | Runs | Pass rate | Schema valid | Domain valid | Correct requested kind/tool | Median wall ms |
| --- | --- | ---: | ---: | ---: | ---: | ---: | ---: |
| `qwen3:14b` | structured_schema | 6 | 100.0% | 100.0% | 100.0% | 100.0% | 8898 |
| `qwen3:14b` | tool_calling | 6 | 100.0% | 100.0% | 100.0% | 100.0% | 9955 |

Fixture assertions are deterministic lexical checks over fixed synthetic facts and hostile terms; they are not a substitute for human quality review.

## Recommendation

Use `qwen3:14b` via `structured_schema`: 100.0% pass rate (6/6), median wall latency 8898 ms. Ranking is highest pass rate, then lowest median wall latency.
