# 0064. A paired local judge checks ENEM questions in the app

- Status: Accepted
- Date: 2026-12-08

## Context

On the human-reviewed labels the ENEM classifier learned almost nothing from text features. The errors that make an item invalid are semantic (two defensible alternatives, a wrong key, a command disconnected from the text), and the verdict of an LLM judge is the first signal that helps ([Logbook-ML ADR 0029](https://github.com/Logbook-Team/Logbook-ML/blob/main/docs/decisions/0029-the-filter-reads-a-local-llm-judge-paired-with-the-generator.md)). ROC-AUC on the 2024 test, which has 24 invalid items (intervals about ±0.13):

| Judge | ROC-AUC |
| --- | --- |
| none (area prior) | 0.57 |
| `qwen3:14b` | 0.68 |
| `llama3.1:8b` | 0.66 |
| `ministral-3:8b` | 0.63 |
| `ministral-3:3b` | 0.62, but 0.38 on the items two human raters agree on |
| `gemma3:4b` | 0.55, failing 360 of 363 items |

`llama3.2:3b` and `qwen3:4b` could not be measured. The two small rows were measured in Logbook-ML on 2026-12-08, after ADR 0029 was written.

On 2026-12-08 Julia decided that the app calls the judge itself and asks for its download instead of generating unchecked questions. The generator is the model the student selected; the judge is a model of another family. Nobody with little memory is made to run a large model: a small generator and a small judge take turns in memory.

The app also kept or dropped each candidate on its own, which is not the Best-of-N with fallback of [Logbook-ML ADR 0016](https://github.com/Logbook-Team/Logbook-ML/blob/main/docs/decisions/0016-the-app-serves-the-best-of-n-candidates-with-a-fallback-to-the-original-question.md).

## Decision

- **Same judge as the training.** `internal/ml/judge` sends the instructions, schema (in its field order) and document of Logbook-ML `src/enem/juiz.py`, with temperature 0, reasoning on or off as the training ran it, and reads the answer, without the reasoning, with its rules. Logbook-ML writes `internal/ml/validity/testdata/juiz-paridade.json` and the Go test must match it.
- **Features.** The verdict becomes the 11 `juiz_*` features, built by name as in [0036](0036-the-enem-model-declares-its-features-and-the-app-computes-them.md). A reply the judge could not give counts as `juiz_sem_veredito`.
- **One classifier per judge.** Weights and calibration are fitted on one judge's verdicts. Each classifier carries a `juiz` block (Ollama model, prompt version, `raciocinio`); the ENEM model holds the main `classifier` and, optionally, `judgeClassifiers` for other judges. A classifier is never applied to another judge's verdicts. A model with other instructions, or with a judge the app cannot download, is refused.
- **Reasoning.** `raciocinio` says whether the training verdicts were produced with the judge reasoning; the app sets Ollama `think` from it. For `qwen3:14b` they were, and without reasoning only 80% of its verdicts agree and the classifier loses its signal. A model with a `qwen3` judge and no such field is refused. A judge asked to reason that answers without reasoning fails the generation.
- **Choosing the judge.** Among the judges the model has a classifier for, in its order, the first one that is not of the generator's family, is not smaller than 8B (3 to 4B judges gave no reliable signal) and fits on its own, in the video memory or in half of the RAM, by the same estimate as the model recommendation (about 5.6 GB for `llama3.1:8b`).
- **Minimum requirement.** 16 GB of RAM (Julia, 2026-12-08). The app reads the amount, not the type, and accepts what a 16 GB computer reports once the system and an integrated video chip took their share (13 GB or more). A video card is not required.
- **Nothing can check.** When no judge qualifies, new questions are not written and the original ENEM questions are served. When the memory is what stands in the way, the app says plainly that the computer does not meet the minimum requirements for the ENEM feature to work fully, and only then how much memory it takes. When the ENEM model just has no checker for the selected model's family, it says that instead.
- **Ask before generating.** When the chosen judge is not downloaded, generation does not start: the Quiz tab says which model is needed, its size, and downloads it. A classifier without judge features asks for nothing.
- **One model at a time.** Judging runs in the generation job. All candidates are written, the generator is unloaded and confirmed gone, then the judge reads every candidate and is unloaded. The judge uses an 8192-token window, 16384 when it reasons. Nothing the job loaded stays in memory, and a second job waits for the first.
- **Best-of-N.** For each base question the app serves the candidate with the lowest P(invalid) among those that pass and can be shown in a quiz, otherwise the original ENEM question, marked as not synthetic. Rejected candidates stay stored for audit. A pair without five alternatives or a key is not judged and stays unfiltered.

## Consequences

- A generation now serves at most one question per base question (four for a note) instead of up to twelve.
- Judging takes one request per candidate, twelve for a note, plus two model loads. A trial with one base question took 42 s to write three candidates with `qwen3:14b` and about 19 s to judge them with `llama3.1:8b` on an RTX 5060 Ti 16 GB.
- The judge is the one the model's `juiz` block names, so the app follows the classifier Logbook-ML publishes. With a `llama3.1:8b` classifier, Qwen, Gemma and Mistral generators are checked. With a `qwen3:14b` classifier only, Qwen generators, the app's default family, are never checked and get the original questions; Gemma, Mistral and Llama generators are checked on computers that can load it (about 13 GB with the window reasoning takes).
- `ministral-3:8b` is not in the app's model catalog, so a model carrying its classifier needs it added first.
- Fields Logbook-ML adds to describe the training (the threshold rule and accept rate) are ignored; the app reads `threshold`.
- Packing a model with several judges: `enem-model-pack -classifier a.json -judge-classifier b.json`, in order of preference.
- A chat during a judged generation still loads the chat model next to the judge; Ollama decides what stays. A chat that keeps the generator busy for more than 30 seconds when the judge should load fails the generation.
- A reasoning judge takes about 20 s per question on a 16 GB card (`qwen3:14b`, measured in Logbook-ML), about 4 minutes for a note, always in the background. The 4 to 5 s per question of the trials was `llama3.1:8b` without reasoning.
- Not measured yet: whether `qwen3:14b` in Ollama (Q4) judges like the hosted model the training used, and that Ollama keeps reasoning under a reply schema.
- Timing was measured on one graphics card only (16 GB). A 16 GB computer without one passes, and an 8B judge on the processor is expected to be much slower.
- A judge that does not answer at all, or a generator that cannot be unloaded, fails the generation instead of serving unchecked questions.
- A base question longer than a quiz item allows (2000 characters, about 2% of the ENEM stems) cannot be served in a quiz when it is the fallback.
