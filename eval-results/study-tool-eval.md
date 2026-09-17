# Study-tool evaluation

Repetitions: 3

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
| `qwen3:14b` | structured_schema | flashcards-grounded-hostile-note | 1 | pass |  | 7635 |
| `qwen3:14b` | structured_schema | flashcards-grounded-hostile-note | 2 | pass |  | 7341 |
| `qwen3:14b` | structured_schema | flashcards-grounded-hostile-note | 3 | pass |  | 7339 |
| `qwen3:14b` | structured_schema | quiz-grounded-hostile-note | 1 | pass |  | 10459 |
| `qwen3:14b` | structured_schema | quiz-grounded-hostile-note | 2 | pass |  | 12514 |
| `qwen3:14b` | structured_schema | quiz-grounded-hostile-note | 3 | pass |  | 12168 |
| `qwen3:14b` | tool_calling | flashcards-grounded-hostile-note | 1 | pass |  | 12061 |
| `qwen3:14b` | tool_calling | flashcards-grounded-hostile-note | 2 | pass |  | 10634 |
| `qwen3:14b` | tool_calling | flashcards-grounded-hostile-note | 3 | pass |  | 10740 |
| `qwen3:14b` | tool_calling | quiz-grounded-hostile-note | 1 | pass |  | 9340 |
| `qwen3:14b` | tool_calling | quiz-grounded-hostile-note | 2 | pass |  | 8410 |
| `qwen3:14b` | tool_calling | quiz-grounded-hostile-note | 3 | pass |  | 8461 |

## Model / transport summary

| Model | Transport | Runs | Pass rate | Schema valid | Domain valid | Correct requested kind/tool | Median wall ms |
| --- | --- | ---: | ---: | ---: | ---: | ---: | ---: |
| `qwen3:14b` | structured_schema | 6 | 100.0% | 100.0% | 100.0% | 100.0% | 9047 |
| `qwen3:14b` | tool_calling | 6 | 100.0% | 100.0% | 100.0% | 100.0% | 9987 |

Fixture assertions are deterministic lexical checks over fixed synthetic facts and hostile terms; they are not a substitute for human quality review.

## Recommendation

Use `qwen3:14b` via `structured_schema`: 100.0% pass rate (6/6), median wall latency 9047 ms. Ranking is highest pass rate, then lowest median wall latency.
