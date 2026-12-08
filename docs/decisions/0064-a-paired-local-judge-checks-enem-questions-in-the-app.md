# 0064. A paired local judge checks ENEM questions in the app

- Status: Accepted
- Date: 2026-12-08

## Context

On the human-reviewed labels the ENEM classifier learned almost nothing from text features. The errors that make an item invalid are semantic (two defensible alternatives, a wrong key, a command disconnected from the text), and the verdict of an LLM judge is the first signal that helps ([Logbook-ML ADR 0029](https://github.com/Logbook-Team/Logbook-ML/blob/main/docs/decisions/0029-the-filter-reads-a-local-llm-judge-paired-with-the-generator.md)). Only judges of 8B or more were measured so far.

On 2026-12-08 Julia decided that the app calls the judge itself and asks for its download instead of generating unchecked questions. The generator is the model the student selected; the judge is a model of another family. Nobody with little memory is made to run a large model: a small generator and a small judge take turns in memory.

The app also kept or dropped each candidate on its own, which is not the Best-of-N with fallback of [Logbook-ML ADR 0016](https://github.com/Logbook-Team/Logbook-ML/blob/main/docs/decisions/0016-the-app-serves-the-best-of-n-candidates-with-a-fallback-to-the-original-question.md).

## Decision

- **Same judge as the training.** `internal/ml/judge` sends the instructions, schema (in its field order) and document of Logbook-ML `src/enem/juiz.py`, with temperature 0 and no reasoning, and reads the reply with its rules. Logbook-ML writes `internal/ml/validity/testdata/juiz-paridade.json` and the Go test must match it.
- **Features.** The verdict becomes the 11 `juiz_*` features, built by name as in [0036](0036-the-enem-model-declares-its-features-and-the-app-computes-them.md). A reply the judge could not give counts as `juiz_sem_veredito`.
- **One classifier per judge.** Weights and calibration are fitted on one judge's verdicts. Each classifier carries a `juiz` block (Ollama model, prompt version); the ENEM model holds the main `classifier` and, optionally, `judgeClassifiers` for other judges. A classifier is never applied to another judge's verdicts. A model with other instructions, or with a judge the app cannot download, is refused.
- **Choosing the judge.** Among the judges the model has a classifier for, in its order, the first one that is not of the generator's family and fits the computer's memory, by the same estimate as the model recommendation.
- **Nothing can check.** When no judge qualifies, new questions are not written: the app says so, names the judge that would fit a larger computer when there is one, and serves the original ENEM questions.
- **Ask before generating.** When the chosen judge is not downloaded, generation does not start: the Quiz tab says which model is needed, its size, and downloads it. A classifier without judge features asks for nothing.
- **One model at a time.** Judging runs in the generation job. All candidates are written, the generator is unloaded and confirmed gone, then the judge reads every candidate and is unloaded. The judge uses an 8192-token window. Nothing the job loaded stays in memory, and a second job waits for the first.
- **Best-of-N.** For each base question the app serves the candidate with the lowest P(invalid) among those that pass and can be shown in a quiz, otherwise the original ENEM question, marked as not synthetic. Rejected candidates stay stored for audit. A pair without five alternatives or a key is not judged and stays unfiltered.

## Consequences

- A generation now serves at most one question per base question (four for a note) instead of up to twelve.
- Judging takes one request per candidate, twelve for a note, plus two model loads. A trial with one base question took 42 s to write three candidates with `qwen3:14b` and about 19 s to judge them with `llama3.1:8b` on an RTX 5060 Ti 16 GB.
- The only judge classifier trained so far is for `llama3.1:8b`. Until Logbook-ML trains one for a small judge of another family, students with a Llama generator, or with too little memory for `llama3.1:8b`, get the original questions.
- Packing a model with several judges: `enem-model-pack -classifier a.json -judge-classifier b.json`, in order of preference.
- A chat during a judged generation still loads the chat model next to the judge; Ollama decides what stays.
- A judge that does not answer at all, or a generator that cannot be unloaded, fails the generation instead of serving unchecked questions.
- A base question longer than a quiz item allows (2000 characters, about 2% of the ENEM stems) cannot be served in a quiz when it is the fallback.
