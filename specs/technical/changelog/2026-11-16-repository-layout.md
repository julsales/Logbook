# Repository layout and commit conventions — 2026-11-16

The repository root and test locations were reorganized (#159) so each kind of file has one obvious home.

- Go tests stay beside their package as `*_test.go`: Go only exposes package-private code to tests in the same directory, and `package main` cannot be imported from elsewhere.
- Frontend tests moved from beside the components into `frontend/src/tests/`, mirroring `components/` and `lib/`, so `src/components` and `src/lib` hold only production code.
- CI test scripts moved from `scripts/` to `tests/ci/`, and the documentation consistency test from `specs/` to `tests/docs/`. `scripts/` keeps packaging, release and smoke helpers.
- AppImage Docker files moved from the root to `build/linux/`.
- `.impeccable/` is local design-review tool output and is ignored. `.claude/` and `.cursor/` stay versioned.
- Study-tool evaluation reports moved from `eval-results/` to `scripts/eval-study-tools/results/`, next to the script that produces them. They stay versioned because they are the evidence for which AI models remain in the app.
- Commit messages and pull request titles follow English Conventional Commits without AI-tool trailers; the rule itself lives in `AGENTS.md` ("Commits and pull requests").
