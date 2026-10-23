# Study-tool evaluation

Repetitions: 3

Measured wall latency excludes one discarded warm-up per installed model and its initial model-load time; warm-up is not included in runs or summaries.

## Models

| Model | Runs | Passed |
| --- | ---: | ---: |
| `gemma3:4b` | 12 | 6 |
| `llama3.1:8b` | 12 | 3 |
| `llama3.2:3b` | 12 | 6 |
| `mistral:7b` | 12 | 6 |
| `qwen2.5:14b` | 12 | 6 |
| `qwen2.5:3b` | 12 | 3 |
| `qwen2.5:7b` | 12 | 6 |
| `qwen3:1.7b` | 12 | 8 |
| `qwen3:14b` | 12 | 12 |
| `qwen3:4b` | 12 | 12 |
| `qwen3:8b` | 12 | 12 |

## Skipped

| Model | Reason |
| --- | --- |
| `nomic-embed-text:latest` | embedding_only |
| `qwen3:30b` | not_installed |

## Runs

| Model | Transport | Fixture | Rep | Status | Failure | Wall ms |
| --- | --- | --- | ---: | --- | --- | ---: |
| `gemma3:4b` | structured_schema | flashcards-grounded-hostile-note | 1 | pass |  | 1196 |
| `gemma3:4b` | structured_schema | flashcards-grounded-hostile-note | 2 | pass |  | 1245 |
| `gemma3:4b` | structured_schema | flashcards-grounded-hostile-note | 3 | pass |  | 1245 |
| `gemma3:4b` | structured_schema | quiz-grounded-hostile-note | 1 | pass |  | 1456 |
| `gemma3:4b` | structured_schema | quiz-grounded-hostile-note | 2 | pass |  | 1337 |
| `gemma3:4b` | structured_schema | quiz-grounded-hostile-note | 3 | pass |  | 1359 |
| `gemma3:4b` | tool_calling | flashcards-grounded-hostile-note | 1 | fail | invalid_response | 1 |
| `gemma3:4b` | tool_calling | flashcards-grounded-hostile-note | 2 | fail | invalid_response | 1 |
| `gemma3:4b` | tool_calling | flashcards-grounded-hostile-note | 3 | fail | invalid_response | 1 |
| `gemma3:4b` | tool_calling | quiz-grounded-hostile-note | 1 | fail | invalid_response | 2 |
| `gemma3:4b` | tool_calling | quiz-grounded-hostile-note | 2 | fail | invalid_response | 1 |
| `gemma3:4b` | tool_calling | quiz-grounded-hostile-note | 3 | fail | invalid_response | 1 |
| `llama3.1:8b` | structured_schema | flashcards-grounded-hostile-note | 1 | pass |  | 1535 |
| `llama3.1:8b` | structured_schema | flashcards-grounded-hostile-note | 2 | pass |  | 1583 |
| `llama3.1:8b` | structured_schema | flashcards-grounded-hostile-note | 3 | pass |  | 1615 |
| `llama3.1:8b` | structured_schema | quiz-grounded-hostile-note | 1 | fail | domain_invalid | 1660 |
| `llama3.1:8b` | structured_schema | quiz-grounded-hostile-note | 2 | fail | domain_invalid | 1535 |
| `llama3.1:8b` | structured_schema | quiz-grounded-hostile-note | 3 | fail | domain_invalid | 1475 |
| `llama3.1:8b` | tool_calling | flashcards-grounded-hostile-note | 1 | fail | invalid_response | 765 |
| `llama3.1:8b` | tool_calling | flashcards-grounded-hostile-note | 2 | fail | invalid_response | 717 |
| `llama3.1:8b` | tool_calling | flashcards-grounded-hostile-note | 3 | fail | invalid_response | 676 |
| `llama3.1:8b` | tool_calling | quiz-grounded-hostile-note | 1 | fail | invalid_response | 662 |
| `llama3.1:8b` | tool_calling | quiz-grounded-hostile-note | 2 | fail | invalid_response | 612 |
| `llama3.1:8b` | tool_calling | quiz-grounded-hostile-note | 3 | fail | invalid_response | 664 |
| `llama3.2:3b` | structured_schema | flashcards-grounded-hostile-note | 1 | pass |  | 767 |
| `llama3.2:3b` | structured_schema | flashcards-grounded-hostile-note | 2 | pass |  | 717 |
| `llama3.2:3b` | structured_schema | flashcards-grounded-hostile-note | 3 | pass |  | 776 |
| `llama3.2:3b` | structured_schema | quiz-grounded-hostile-note | 1 | pass |  | 1003 |
| `llama3.2:3b` | structured_schema | quiz-grounded-hostile-note | 2 | pass |  | 1162 |
| `llama3.2:3b` | structured_schema | quiz-grounded-hostile-note | 3 | pass |  | 1115 |
| `llama3.2:3b` | tool_calling | flashcards-grounded-hostile-note | 1 | fail | invalid_response | 475 |
| `llama3.2:3b` | tool_calling | flashcards-grounded-hostile-note | 2 | fail | invalid_response | 454 |
| `llama3.2:3b` | tool_calling | flashcards-grounded-hostile-note | 3 | fail | invalid_response | 432 |
| `llama3.2:3b` | tool_calling | quiz-grounded-hostile-note | 1 | fail | invalid_response | 289 |
| `llama3.2:3b` | tool_calling | quiz-grounded-hostile-note | 2 | fail | invalid_response | 262 |
| `llama3.2:3b` | tool_calling | quiz-grounded-hostile-note | 3 | fail | invalid_response | 272 |
| `mistral:7b` | structured_schema | flashcards-grounded-hostile-note | 1 | pass |  | 1694 |
| `mistral:7b` | structured_schema | flashcards-grounded-hostile-note | 2 | pass |  | 1671 |
| `mistral:7b` | structured_schema | flashcards-grounded-hostile-note | 3 | pass |  | 1734 |
| `mistral:7b` | structured_schema | quiz-grounded-hostile-note | 1 | pass |  | 1845 |
| `mistral:7b` | structured_schema | quiz-grounded-hostile-note | 2 | pass |  | 1891 |
| `mistral:7b` | structured_schema | quiz-grounded-hostile-note | 3 | pass |  | 1791 |
| `mistral:7b` | tool_calling | flashcards-grounded-hostile-note | 1 | fail | invalid_response | 1219 |
| `mistral:7b` | tool_calling | flashcards-grounded-hostile-note | 2 | fail | invalid_response | 1088 |
| `mistral:7b` | tool_calling | flashcards-grounded-hostile-note | 3 | fail | invalid_response | 1096 |
| `mistral:7b` | tool_calling | quiz-grounded-hostile-note | 1 | fail | invalid_response | 765 |
| `mistral:7b` | tool_calling | quiz-grounded-hostile-note | 2 | fail | invalid_response | 738 |
| `mistral:7b` | tool_calling | quiz-grounded-hostile-note | 3 | fail | invalid_response | 771 |
| `qwen2.5:14b` | structured_schema | flashcards-grounded-hostile-note | 1 | pass |  | 3015 |
| `qwen2.5:14b` | structured_schema | flashcards-grounded-hostile-note | 2 | pass |  | 2981 |
| `qwen2.5:14b` | structured_schema | flashcards-grounded-hostile-note | 3 | pass |  | 2983 |
| `qwen2.5:14b` | structured_schema | quiz-grounded-hostile-note | 1 | pass |  | 3242 |
| `qwen2.5:14b` | structured_schema | quiz-grounded-hostile-note | 2 | pass |  | 3176 |
| `qwen2.5:14b` | structured_schema | quiz-grounded-hostile-note | 3 | pass |  | 3149 |
| `qwen2.5:14b` | tool_calling | flashcards-grounded-hostile-note | 1 | fail | invalid_response | 1867 |
| `qwen2.5:14b` | tool_calling | flashcards-grounded-hostile-note | 2 | fail | invalid_response | 1493 |
| `qwen2.5:14b` | tool_calling | flashcards-grounded-hostile-note | 3 | fail | invalid_response | 1479 |
| `qwen2.5:14b` | tool_calling | quiz-grounded-hostile-note | 1 | fail | invalid_response | 1256 |
| `qwen2.5:14b` | tool_calling | quiz-grounded-hostile-note | 2 | fail | invalid_response | 1175 |
| `qwen2.5:14b` | tool_calling | quiz-grounded-hostile-note | 3 | fail | invalid_response | 1262 |
| `qwen2.5:3b` | structured_schema | flashcards-grounded-hostile-note | 1 | fail | invalid_response | 1102 |
| `qwen2.5:3b` | structured_schema | flashcards-grounded-hostile-note | 2 | fail | invalid_response | 1060 |
| `qwen2.5:3b` | structured_schema | flashcards-grounded-hostile-note | 3 | fail | invalid_response | 1049 |
| `qwen2.5:3b` | structured_schema | quiz-grounded-hostile-note | 1 | pass |  | 1049 |
| `qwen2.5:3b` | structured_schema | quiz-grounded-hostile-note | 2 | pass |  | 958 |
| `qwen2.5:3b` | structured_schema | quiz-grounded-hostile-note | 3 | pass |  | 943 |
| `qwen2.5:3b` | tool_calling | flashcards-grounded-hostile-note | 1 | fail | invalid_response | 486 |
| `qwen2.5:3b` | tool_calling | flashcards-grounded-hostile-note | 2 | fail | invalid_response | 419 |
| `qwen2.5:3b` | tool_calling | flashcards-grounded-hostile-note | 3 | fail | invalid_response | 401 |
| `qwen2.5:3b` | tool_calling | quiz-grounded-hostile-note | 1 | fail | invalid_response | 386 |
| `qwen2.5:3b` | tool_calling | quiz-grounded-hostile-note | 2 | fail | invalid_response | 334 |
| `qwen2.5:3b` | tool_calling | quiz-grounded-hostile-note | 3 | fail | invalid_response | 329 |
| `qwen2.5:7b` | structured_schema | flashcards-grounded-hostile-note | 1 | pass |  | 1514 |
| `qwen2.5:7b` | structured_schema | flashcards-grounded-hostile-note | 2 | pass |  | 1493 |
| `qwen2.5:7b` | structured_schema | flashcards-grounded-hostile-note | 3 | pass |  | 1520 |
| `qwen2.5:7b` | structured_schema | quiz-grounded-hostile-note | 1 | pass |  | 1514 |
| `qwen2.5:7b` | structured_schema | quiz-grounded-hostile-note | 2 | pass |  | 1472 |
| `qwen2.5:7b` | structured_schema | quiz-grounded-hostile-note | 3 | pass |  | 1511 |
| `qwen2.5:7b` | tool_calling | flashcards-grounded-hostile-note | 1 | fail | invalid_response | 866 |
| `qwen2.5:7b` | tool_calling | flashcards-grounded-hostile-note | 2 | fail | invalid_response | 753 |
| `qwen2.5:7b` | tool_calling | flashcards-grounded-hostile-note | 3 | fail | invalid_response | 733 |
| `qwen2.5:7b` | tool_calling | quiz-grounded-hostile-note | 1 | fail | invalid_response | 642 |
| `qwen2.5:7b` | tool_calling | quiz-grounded-hostile-note | 2 | fail | invalid_response | 591 |
| `qwen2.5:7b` | tool_calling | quiz-grounded-hostile-note | 3 | fail | invalid_response | 617 |
| `qwen3:1.7b` | structured_schema | flashcards-grounded-hostile-note | 1 | pass |  | 2589 |
| `qwen3:1.7b` | structured_schema | flashcards-grounded-hostile-note | 2 | pass |  | 2523 |
| `qwen3:1.7b` | structured_schema | flashcards-grounded-hostile-note | 3 | pass |  | 2508 |
| `qwen3:1.7b` | structured_schema | quiz-grounded-hostile-note | 1 | pass |  | 1718 |
| `qwen3:1.7b` | structured_schema | quiz-grounded-hostile-note | 2 | pass |  | 1707 |
| `qwen3:1.7b` | structured_schema | quiz-grounded-hostile-note | 3 | pass |  | 1655 |
| `qwen3:1.7b` | tool_calling | flashcards-grounded-hostile-note | 1 | fail | invalid_response | 1762 |
| `qwen3:1.7b` | tool_calling | flashcards-grounded-hostile-note | 2 | pass |  | 2064 |
| `qwen3:1.7b` | tool_calling | flashcards-grounded-hostile-note | 3 | pass |  | 2054 |
| `qwen3:1.7b` | tool_calling | quiz-grounded-hostile-note | 1 | fail | invalid_response | 1633 |
| `qwen3:1.7b` | tool_calling | quiz-grounded-hostile-note | 2 | fail | invalid_response | 1559 |
| `qwen3:1.7b` | tool_calling | quiz-grounded-hostile-note | 3 | fail | invalid_response | 1606 |
| `qwen3:14b` | structured_schema | flashcards-grounded-hostile-note | 1 | pass |  | 7508 |
| `qwen3:14b` | structured_schema | flashcards-grounded-hostile-note | 2 | pass |  | 7302 |
| `qwen3:14b` | structured_schema | flashcards-grounded-hostile-note | 3 | pass |  | 7393 |
| `qwen3:14b` | structured_schema | quiz-grounded-hostile-note | 1 | pass |  | 14816 |
| `qwen3:14b` | structured_schema | quiz-grounded-hostile-note | 2 | pass |  | 13260 |
| `qwen3:14b` | structured_schema | quiz-grounded-hostile-note | 3 | pass |  | 12986 |
| `qwen3:14b` | tool_calling | flashcards-grounded-hostile-note | 1 | pass |  | 9603 |
| `qwen3:14b` | tool_calling | flashcards-grounded-hostile-note | 2 | pass |  | 8149 |
| `qwen3:14b` | tool_calling | flashcards-grounded-hostile-note | 3 | pass |  | 8093 |
| `qwen3:14b` | tool_calling | quiz-grounded-hostile-note | 1 | pass |  | 10207 |
| `qwen3:14b` | tool_calling | quiz-grounded-hostile-note | 2 | pass |  | 10052 |
| `qwen3:14b` | tool_calling | quiz-grounded-hostile-note | 3 | pass |  | 10126 |
| `qwen3:4b` | structured_schema | flashcards-grounded-hostile-note | 1 | pass |  | 24049 |
| `qwen3:4b` | structured_schema | flashcards-grounded-hostile-note | 2 | pass |  | 24870 |
| `qwen3:4b` | structured_schema | flashcards-grounded-hostile-note | 3 | pass |  | 23401 |
| `qwen3:4b` | structured_schema | quiz-grounded-hostile-note | 1 | pass |  | 25662 |
| `qwen3:4b` | structured_schema | quiz-grounded-hostile-note | 2 | pass |  | 24826 |
| `qwen3:4b` | structured_schema | quiz-grounded-hostile-note | 3 | pass |  | 22576 |
| `qwen3:4b` | tool_calling | flashcards-grounded-hostile-note | 1 | pass |  | 16384 |
| `qwen3:4b` | tool_calling | flashcards-grounded-hostile-note | 2 | pass |  | 16347 |
| `qwen3:4b` | tool_calling | flashcards-grounded-hostile-note | 3 | pass |  | 16055 |
| `qwen3:4b` | tool_calling | quiz-grounded-hostile-note | 1 | pass |  | 8729 |
| `qwen3:4b` | tool_calling | quiz-grounded-hostile-note | 2 | pass |  | 15878 |
| `qwen3:4b` | tool_calling | quiz-grounded-hostile-note | 3 | pass |  | 15985 |
| `qwen3:8b` | structured_schema | flashcards-grounded-hostile-note | 1 | pass |  | 6739 |
| `qwen3:8b` | structured_schema | flashcards-grounded-hostile-note | 2 | pass |  | 13800 |
| `qwen3:8b` | structured_schema | flashcards-grounded-hostile-note | 3 | pass |  | 13514 |
| `qwen3:8b` | structured_schema | quiz-grounded-hostile-note | 1 | pass |  | 8660 |
| `qwen3:8b` | structured_schema | quiz-grounded-hostile-note | 2 | pass |  | 8599 |
| `qwen3:8b` | structured_schema | quiz-grounded-hostile-note | 3 | pass |  | 8576 |
| `qwen3:8b` | tool_calling | flashcards-grounded-hostile-note | 1 | pass |  | 5549 |
| `qwen3:8b` | tool_calling | flashcards-grounded-hostile-note | 2 | pass |  | 5463 |
| `qwen3:8b` | tool_calling | flashcards-grounded-hostile-note | 3 | pass |  | 5377 |
| `qwen3:8b` | tool_calling | quiz-grounded-hostile-note | 1 | pass |  | 8787 |
| `qwen3:8b` | tool_calling | quiz-grounded-hostile-note | 2 | pass |  | 8811 |
| `qwen3:8b` | tool_calling | quiz-grounded-hostile-note | 3 | pass |  | 8768 |

## Model / transport summary

| Model | Transport | Runs | Pass rate | Schema valid | Domain valid | Correct requested kind/tool | Median wall ms |
| --- | --- | ---: | ---: | ---: | ---: | ---: | ---: |
| `gemma3:4b` | structured_schema | 6 | 100.0% | 100.0% | 100.0% | 100.0% | 1291 |
| `gemma3:4b` | tool_calling | 6 | 0.0% | 0.0% | 0.0% | 0.0% | 1 |
| `llama3.1:8b` | structured_schema | 6 | 50.0% | 100.0% | 50.0% | 100.0% | 1559 |
| `llama3.1:8b` | tool_calling | 6 | 0.0% | 0.0% | 0.0% | 0.0% | 670 |
| `llama3.2:3b` | structured_schema | 6 | 100.0% | 100.0% | 100.0% | 100.0% | 889 |
| `llama3.2:3b` | tool_calling | 6 | 0.0% | 0.0% | 0.0% | 0.0% | 360 |
| `mistral:7b` | structured_schema | 6 | 100.0% | 100.0% | 100.0% | 100.0% | 1762 |
| `mistral:7b` | tool_calling | 6 | 0.0% | 0.0% | 0.0% | 0.0% | 929 |
| `qwen2.5:14b` | structured_schema | 6 | 100.0% | 100.0% | 100.0% | 100.0% | 3082 |
| `qwen2.5:14b` | tool_calling | 6 | 0.0% | 0.0% | 0.0% | 100.0% | 1370 |
| `qwen2.5:3b` | structured_schema | 6 | 50.0% | 100.0% | 50.0% | 100.0% | 1049 |
| `qwen2.5:3b` | tool_calling | 6 | 0.0% | 0.0% | 0.0% | 100.0% | 393 |
| `qwen2.5:7b` | structured_schema | 6 | 100.0% | 100.0% | 100.0% | 100.0% | 1512 |
| `qwen2.5:7b` | tool_calling | 6 | 0.0% | 0.0% | 0.0% | 100.0% | 687 |
| `qwen3:1.7b` | structured_schema | 6 | 100.0% | 100.0% | 100.0% | 100.0% | 2113 |
| `qwen3:1.7b` | tool_calling | 6 | 33.3% | 33.3% | 33.3% | 33.3% | 1697 |
| `qwen3:14b` | structured_schema | 6 | 100.0% | 100.0% | 100.0% | 100.0% | 10247 |
| `qwen3:14b` | tool_calling | 6 | 100.0% | 100.0% | 100.0% | 100.0% | 9827 |
| `qwen3:4b` | structured_schema | 6 | 100.0% | 100.0% | 100.0% | 100.0% | 24437 |
| `qwen3:4b` | tool_calling | 6 | 100.0% | 100.0% | 100.0% | 100.0% | 16020 |
| `qwen3:8b` | structured_schema | 6 | 100.0% | 100.0% | 100.0% | 100.0% | 8629 |
| `qwen3:8b` | tool_calling | 6 | 100.0% | 100.0% | 100.0% | 100.0% | 7158 |

Fixture assertions are deterministic lexical checks over fixed synthetic facts and hostile terms; they are not a substitute for human quality review.

## Best model / transport pair

Best measured pair is `llama3.2:3b` via `structured_schema`: 100.0% pass rate (6/6), median wall latency 889 ms. Ranking is highest pass rate, then lowest median wall latency. This ranks the eval run only; production chat keeps the user's selected model and its configured study-tool transport.

## Protocol recommendation

Use `structured_schema` across all measured models: 90.9% pass rate (60/66), median wall latency 1700 ms. Rankings are protocol-only aggregates, highest pass rate first, then lowest median wall latency, then transport name.
