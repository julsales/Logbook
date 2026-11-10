# 2026-11-10 — ML features become an optional, separated pack

The ML-track features were spread over Settings → Workspace (dataset import), the note's Quiz and Flashcards tabs, and the review screen, with nothing marking them as ML, and their code sat among the core packages. The maintainer asked for them to be clearly separated in the code and in the app, as something you download.

- App: the ENEM pack is installed from Settings → AI and Chat → "Optional packs" with a download button (in-app download of `maritaca-ai/enem`, or "Import from a folder instead" offline). Before it is installed nothing ENEM appears; after, each ML surface carries an "ML" badge.
- Code: `internal/ml/{enem,enemstudy,derived,labeling,validity,rageval,studystats}`, `app_ml.go`, `frontend/src/ml/`. `enem.Downloader` is the Go port of `scripts/fetch-enem-dataset.py`, which stays for the CLI experiments.
