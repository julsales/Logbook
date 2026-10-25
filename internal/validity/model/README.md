# Shipped questao_valida classifier

`validity.Shipped` embeds `validity-model.json` from this folder into the app build. To ship a trained classifier, copy the export of `go run ./cmd/logbook-ml classify-train` (default `ml-experiments/validity-model.json`) here and commit it.

Without that file the app runs with no classifier, and every derived question is stored as `unfiltered`. A model whose feature list differs from `validity.FeatureNames` fails `TestShippedClassifierLoadsOrIsAbsent`, so it cannot ship by mistake.
