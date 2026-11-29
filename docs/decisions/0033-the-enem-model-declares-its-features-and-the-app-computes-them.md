# 0033. The ENEM model declares its features and the app computes them

- Status: Accepted
- Date: 2026-11-29

## Context

The ENEM classifier trained in Logbook-ML grew past the 8 embedding features: it now reads 34 lexical features (command form, alternative length and overlap, support of the answer in the base text, area) and the model families include LightGBM and XGBoost. Until now the app refused any classifier whose feature list was not exactly the 8 embedding names, so a model with the lexical features could not be downloaded and used. Julia asked on 2026-11-29 to bring the lexical features and boosting into the app, turned on by the ENEM model download.

## Decision

- The exported model lists the features it uses in `featureNames`, in its own order. The app knows the embedding features and the lexical features by name and builds the vector the model asks for. A feature name the build does not know, or a repeated one, refuses the model with a message saying it was trained for a newer app. A model that only uses the embedding features keeps working.
- The lexical features are computed in Go (`internal/ml/validity/lexical.go`) with the same rules as Logbook-ML `src/enem/atributos_lexicais.py`, which is the source of truth. Logbook-ML writes `internal/ml/validity/testdata/lexical-paridade.json` (`src/enem/paridade.py --lexicais`): real silver items and hand-written edge cases with the numbers Python computed. The Go test must match them.
- The app runs boosting models: the export holds each tree's splits and leaf values, with a bias, and P(invalid) is the sigmoid of the sum (LightGBM compares as float64 with `<=`, XGBoost as float32 with `<`). `testdata/sklearn-paridade.json` now includes both families and the test compares them with the library's own probabilities.
- Alternatives get the style of the training items before the lexical features are read (capital first letter, one final period, numbers untouched), because the Logbook-ML generator applies it to every item it writes and the style features would otherwise read the app generator's habits.
- A derived question that cannot be read by a lexical model (no five alternatives or no key) is left `unfiltered`, as when there is no classifier; the quiz is never blocked.
- Activation stays dynamic: the filter reads the installed ENEM model whenever it checks, so downloading a model with lexical features turns them on, and removing it turns them off, without a restart.

## Consequences

- A change of the lexical features in Logbook-ML needs the fixture regenerated and, when a rule changes, the Go port updated in the same pair of pull requests. The fixture test is the alarm.
- The app's runtime generator (`internal/ml/derived`) is not the generator that wrote the training data: the training questions hold only the command, with the support text kept apart, while the app asks the model for self-contained questions. The command features (`cmd_*`) therefore see a different text than in training, and the embedding features have the same gap. This is not fixed here. Until a model is trained on items from the app's generator, or the app's generator copies the one in Logbook-ML ([0032](0032-the-training-dataset-is-generated-in-logbook-ml.md)), the filter's accuracy in the app is not measured.
- The current model is trained on silver labels (a judge model, not people) and is a pipeline test, not a result. The Logbook-ML Model Registry blocks silver-trained models from Production, so the model that gets released is the one trained on the two human raters' labels.
