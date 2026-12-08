# 0064. A paired local judge checks ENEM questions in the app

- Status: Accepted
- Date: 2026-12-08

## Context

On the human-reviewed labels the ENEM classifier learned almost nothing from text features. The errors that make an item invalid are semantic (two defensible alternatives, a wrong key, a command disconnected from the text), and the verdict of an LLM judge is the first signal that helps: on the 2024 test, ROC-AUC 0.57 for the area prior, 0.66 with `llama3.1:8b`, 0.68 with `qwen3:14b` and 0.70 with a panel of four local models ([Logbook-ML ADR 0029](https://github.com/Logbook-Team/Logbook-ML/blob/main/docs/decisions/0029-the-filter-reads-a-local-llm-judge-paired-with-the-generator.md); the test has 24 invalid items, so the intervals are about ±0.13). On 2026-12-08 Julia decided that the app calls the judge itself, that every generator model has a judge of another family, which may be lighter, and that the app asks for its download instead of generating unchecked questions.

The app also kept or dropped each candidate on its own, which is not the Best-of-N with fallback of [Logbook-ML ADR 0016](https://github.com/Logbook-Team/Logbook-ML/blob/main/docs/decisions/0016-the-app-serves-the-best-of-n-candidates-with-a-fallback-to-the-original-question.md).

## Decision

- **Same judge as the training.** `internal/ml/judge` sends the instructions, schema and document of Logbook-ML `src/enem/juiz.py`, with temperature 0 and no reasoning, and reads the reply with its rules. Logbook-ML writes `internal/ml/validity/testdata/juiz-paridade.json` and the Go test must match it.
- **Features.** The verdict becomes the 11 `juiz_*` features, built by name as in [0036](0036-the-enem-model-declares-its-features-and-the-app-computes-them.md). A reply the judge could not give counts as `juiz_sem_veredito`.
- **The model names its judge.** `validity-model.json` carries a `juiz` block with the Ollama model and the prompt version. A model trained with other instructions, or with a judge the app cannot download, is refused.
- **One judge, of another family.** The app uses the model's judge unless it is of the generator's own family; then the pair table in `internal/ml/judge/pairs.go` decides: `llama3.1:8b` for Qwen generators, `qwen3:14b` for the others. Panels of judges stay a training study and the app does not run them.
- **Ask before generating.** When the classifier reads judge features and the judge is not downloaded, ENEM generation does not start: the Quiz tab says which model is needed, its size, and downloads it. A classifier without judge features asks for nothing.
- **In the background, one model at a time.** Judging runs in the generation job. All candidates are written first, then the generator is unloaded, the judge reads every candidate and is unloaded. Judge models are unloaded on close like any other ([0044](0044-the-app-unloads-the-models-it-used-on-close.md)).
- **Best-of-N.** For each base question the app serves the candidate with the lowest P(invalid) if it passes, otherwise the original ENEM question, marked as not synthetic. Rejected candidates stay stored for audit. A pair without five alternatives or a key is not judged and stays unfiltered.

## Consequences

- A generation now serves at most one question per base question (four for a note) instead of up to twelve.
- Judging takes one request per candidate, twelve for a note: about 4 minutes on an RTX 5060 Ti 16 GB at 20 s per request (measured for `qwen3:14b`). Slower machines wait longer.
- A judge that does not answer at all fails the generation instead of serving unchecked questions.
- The judge changes with the generator, while the classifier was trained with one judge. Its accuracy with the other paired judge is not measured.
- `qwen3:14b` takes about 9 GB, which is a lot for the small non-Qwen generators it checks. Lighter judges are not measured yet.
- A base question longer than a quiz item allows (2000 characters, about 2% of the ENEM stems) cannot be served in a quiz when it is the fallback.
