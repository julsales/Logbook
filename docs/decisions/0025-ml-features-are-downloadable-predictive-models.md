# 0025. ML features are downloadable predictive models

- Status: Accepted
- Date: 2026-11-10

## Context

Migrated from `CONTEXT.md` on 2026-11-16, when decisions moved to ADRs ([0027](0027-record-decisions-as-adrs.md)). The original wording and its history are in the git history of `CONTEXT.md`.

## Decision

- The ML track's contribution in the app is **two auxiliary predictive models the user downloads**: the **ENEM model** (questao_valida classifier, RF04/RF06) and the **Socratic model** (Qwen3-1.7B fine-tuned with QLoRA, RF09–RF11). Both are listed in Settings → AI and Chat → "Predictive models", next to the chat models, with the download icon and an "ML" badge.
- The app ships **no dataset** and never downloads a dataset. The ENEM model is one file (`enem-model.json.gz`) holding the classifier and the text-only ENEM questions it checks against; downloading it is what turns on the ENEM features (quiz section, flashcard action, ENEM progress in reviews). Removing it hides them again.
- With the Socratic model downloaded, Socratic turns in note chat and general chat use it (Ask and Explain keep the selected chat model); without it, Socratic mode uses the selected chat model with the current Socratic instruction ([0030](0030-socratic-mode-falls-back-to-the-current-instruction-without-the-model.md), which replaced this bullet's earlier wording that the mode was off without the model). It is pulled through Ollama from `hf.co/julsales/logbook-socratic-qwen3-1.7b:Q4_K_M`.
- Each predictive model has an evaluation with and without it: the training in Logbook-ML writes `enem-eval.json` for the ENEM model; Logbook-ML `src/socratic/avaliacao.py` compares the Socratic model with the base model under the same current Socratic instruction (RF10; was `logbook-ml socratic-eval` until 2026-11-16).
- Both models are published on **Hugging Face** (decided 2026-11-10), because the app downloads without signing in and this repository is private: the ENEM model as `enem-model.json.gz` in the public model repository `julsales/logbook-enem-model` at a tag, the Socratic model as the GGUF that Ollama pulls from `hf.co/julsales/logbook-socratic-qwen3-1.7b`. A build pins each published version (ENEM: repository, tag and SHA-256, checked after the download); until a trained model is published, its download shows "Not published yet".
- In code, ML-track production Go packages live under `internal/ml/` (`enem`, `enemmodel`, `enemstudy`, `derived`, `labeling`, `validity`, `rageval`, `socratic`, `studystats`), their Wails methods and wiring live in `app_ml.go`, and their frontend lives in `frontend/src/ml/`. Core packages never import `internal/ml/`; only the app wiring does. `internal/rag` stays core because note chat uses it. The offline commands live in `cmd/logbook-ml`; training lives in Logbook-ML.
