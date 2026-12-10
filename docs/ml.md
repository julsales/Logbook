# ML track: what lives here and what lives in Logbook-ML

The ML track is split between two repositories in the Logbook-Team organization (decided 2026-11-16, [ADR 0026](decisions/0026-ml-training-lives-in-logbook-ml-the-app-runs-the-models.md)).

- **[Logbook-ML](https://github.com/Logbook-Team/Logbook-ML) trains the models.** It holds the data, the Python training, MLflow, the ML dashboard, Docker Compose, the course documents and the evaluation of the models themselves. It does not import or run any code from this repository.
- **Logbook (this repository) runs the models.** Everything the app executes stays here in Go and TypeScript: model inference, the model download, the ML screens, and the offline commands that need the app's code (`cmd/logbook-ml`).

The rule of thumb: if the code runs inside the app, or needs the app's code to run, it belongs here. If it trains a model, measures a model on its own, or only reads result files, it belongs in Logbook-ML.

## Examples

| Piece of work | Where | Why |
| --- | --- | --- |
| Training the `questao_valida` classifier (logistic regression, KNN, decision tree, random forest, LightGBM, XGBoost), the holdout, k-fold and leave-one-group-out | Logbook-ML `src/enem/treino.py` | Training, in Python with scikit-learn, LightGBM and XGBoost. |
| Running that classifier on a derived question in the app (logistic regression, KNN, trees, forests, LightGBM, XGBoost; the model lists the features it reads) | Logbook `internal/ml/validity` | The app implements the model in Go from the JSON that training exports. |
| Checking that Go and the training libraries (scikit-learn, LightGBM, XGBoost) give the same probability | both: Logbook-ML `src/enem/paridade.py` writes the fixture, Logbook `internal/ml/validity/testdata/sklearn-paridade.json` and its Go test check it | The fixture is the contract between the two. |
| Computing the 34 lexical features of a derived question and checking them against Python | both: Logbook-ML `src/enem/atributos_lexicais.py` is the source of truth and `paridade.py --lexicais` writes `lexical-paridade.json`; Logbook `internal/ml/validity/lexical.go` and its test | Same contract, same direction: Python decides, Go reproduces ([ADR 0036](decisions/0036-the-enem-model-declares-its-features-and-the-app-computes-them.md)). |
| Judging a derived question with a local model and turning the verdict into the `juiz_*` features | both: Logbook-ML `src/enem/juiz.py` and `atributos_juiz.py` are the source of truth and `paridade.py --juiz` writes `juiz-paridade.json`; Logbook `internal/ml/judge` and its test | The app calls the judge the classifier was trained with, so it sends the same text and reads the reply the same way ([ADR 0064](decisions/0064-a-paired-local-judge-checks-enem-questions-in-the-app.md)). |
| Computing the classifier features from labelled questions (`classify-features`) | Logbook `cmd/logbook-ml` | Uses the app's embeddings and ENEM retrieval. Writes `features.jsonl` into Logbook-ML `data/`. |
| Generating the training dataset of derived questions in batch (sampling, generator, verifier) | Logbook-ML `src/geracao/` | Generating training data is an ML task, and Logbook-ML is the source of the question prompts ([its ADR 0013](https://github.com/Logbook-Team/Logbook-ML/blob/main/docs/decisions/0013-dataset-generation-lives-here-prompts-are-sourced-here.md), [0032](decisions/0032-the-training-dataset-is-generated-in-logbook-ml.md)). The app does not use the dataset generator. |
| Sampling the base questions, the report on generated questions, the blind labeling sheets, agreement and the final labelled dataset | Logbook-ML `src/geracao/` | Moved from `derive-sample`, `derive-report` and `label-*` ([ADR 0033](decisions/0033-sampling-and-labeling-commands-moved-to-logbook-ml.md)). `classify-features` stays here and reads the `labelled.jsonl` they write. The app's runtime generator (`internal/ml/derived`) stays here. |
| Packing the classifier and ENEM questions into `enem-model.json.gz` (`enem-model-pack`) | Logbook `cmd/logbook-ml` | The file format is the app's. |
| Downloading the ENEM model, verifying its sha256, turning the ENEM features on | Logbook `internal/ml/enemmodel`, `app_ml.go`, `frontend/src/ml/` | App code. |
| Fine-tuning the Socratic model (QLoRA on Qwen3-1.7B) and exporting the GGUF | Logbook-ML `src/socratic/` | Training, in Python with PyTorch. |
| Evaluating the Socratic model against the base `qwen3:1.7b` (RF10) | Logbook-ML `src/socratic/avaliacao.py` | It measures the model, not the app, by calling Ollama directly with the same message the app's Socratic mode sends. Its result goes into MLflow with the training. |
| Socratic mode in the chat: the Socratic model when installed, otherwise the selected chat model with the current instruction | Logbook `internal/ml/socratic`, `internal/chat` and their tests | App behaviour. |
| Writing the RF08 query sets and evaluating the app's RAG and general chat (`rag-queries`, `rag-eval`), and timing it on a machine (`bench`) | Logbook `cmd/logbook-ml` | Uses the app's retrievers and chat service. Writes result files into Logbook-ML `data/`. |
| The retrieval report, scoring the two humans' RAG answer sheets, and writing the demo plan B pack | Logbook-ML `src/rag/relatorio.py`, `src/rag/pontuar.py`, `src/geracao/geracao.py planb` | They only read result files ([ADR 0034](decisions/0034-rag-scoring-and-plan-b-pack-moved-to-logbook-ml.md)). |
| MLflow experiments, Model Registry, promotion rules, the ML dashboard, the EDA notebook, the SBC report | Logbook-ML `src/mlflow/`, `app/`, `notebooks/`, `reports/` | They only read training reports and the result files above. |
| ENEM dataset files, labelled data, frozen runs | Logbook-ML `data/` | Training data never comes into this repository. |

Never add training code, training data or Python ML dependencies here. Never make Logbook-ML import this repository.

## How a trained model reaches the app

```text
Logbook-ML                              Logbook                              Hugging Face            App
----------                              -------                              ------------            ---
python3 src/pipeline/run.py
  -> data/validity-model.json
  -> MLflow run, Model Registry
promote to Production
registry.py release enem
  -> data/releases/enem-vN/
                                        go run ./cmd/logbook-ml enem-model-pack
                                          -> enem-model.json.gz + sha256
                                                                             Julia uploads it to
                                                                             julsales/logbook-enem-model,
                                                                             tag vN
                                        set enemmodel.HFRevision = "vN"
                                        and the sha256 in enemmodel.Published
                                                                                                     downloads the file,
                                                                                                     checks the sha256,
                                                                                                     runs the classifier in Go
```

The Socratic model takes a shorter path: Logbook-ML `src/socratic/export.sh --publish` uploads the GGUF to `julsales/logbook-socratic-qwen3-1.7b`, then `socratic.Published` is set to `true` here, and the app pulls `hf.co/julsales/logbook-socratic-qwen3-1.7b:Q4_K_M` through Ollama when the student downloads it.

Models are only ever uploaded by Julia with her account. The step-by-step commands are in Logbook-ML `docs/README.md`, "Publishing the predictive models".

## Where the evaluations live

| Evaluation | Where | Output |
| --- | --- | --- |
| ENEM model, with and without the classifier | Logbook-ML `src/enem/treino.py` | `data/enem-eval.json` |
| Socratic model, with and without (RF10) | Logbook-ML `src/socratic/avaliacao.py` | `data/socratic-eval.json` and the blind rating sheet |
| RAG and general chat of the app (RF08) | Logbook `cmd/logbook-ml rag-queries` and `rag-eval`, then Logbook-ML `src/rag/relatorio.py` (retrieval) or `src/rag/pontuar.py` (human sheets) ([`rag/README.md`](rag/README.md)) | `rag-report.json` in Logbook-ML `data/` |
| Speed on the minimum hardware (LOG-24) | Logbook `cmd/logbook-ml bench` | `bench.json` in Logbook-ML `data/` |

Logbook-ML imports every one of these files into MLflow with `python3 src/mlflow/log_run.py <kind>`, and the dashboard and the report read them from there.

## Working with both repositories

Clone both side by side:

```text
Logbook-Team/
├── Logbook/       this repository
└── Logbook-ML/    training
```

`cmd/logbook-ml` reads and writes Logbook-ML's `data/` folder through `LOGBOOK_ML_DATA`, which defaults to `../Logbook-ML/data`. CI needs no secrets for either repository, because neither one fetches the other.
