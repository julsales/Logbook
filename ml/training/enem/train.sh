#!/usr/bin/env bash
# Treina o classificador questao_valida (RF04), empacota o modelo ENEM e roda a
# avaliação com e sem o modelo. O código de treino é o comando logbook-ml do
# Logbook, porque o app calcula os atributos com esse mesmo código; este script
# só encadeia os comandos e guarda os resultados em ml/experiments/.
#
# Uso (com o Ollama rodando):
#   ml/training/enem/train.sh
#
# Entradas (em ml/experiments/): labelled.jsonl, base-questions.jsonl, enem/ (ml/install.sh)
# Saídas   (em ml/experiments/): features.jsonl, validity-model.json, validity-report.json,
#           enem-model.json.gz, enem-eval.json e uma cópia congelada em evals/enem/<data>-train/

set -euo pipefail

LOGBOOK_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")/../../.." && pwd)"
ROOT="$LOGBOOK_DIR/ml/experiments"
for f in labelled.jsonl base-questions.jsonl; do
  [ -s "$ROOT/$f" ] || { echo "erro: falta $f (rotulagem RF03 e derive-sample RF02)" >&2; exit 1; }
done
ls "$ROOT"/enem/*.jsonl >/dev/null 2>&1 || { echo "erro: falta ml/experiments/enem; rode ml/install.sh" >&2; exit 1; }

cd "$LOGBOOK_DIR"
ml() { go run ./ml/cmd/logbook-ml "$@"; }

commands="$(ml 2>&1 || true)"
if ! grep -q "enem-model-pack" <<<"$commands"; then
  echo "erro: este Logbook ainda não tem enem-model-pack/enem-eval (PRs de ML #150/#151 não mergeados?)" >&2
  exit 1
fi

echo "==> Atributos (precisa do Ollama com nomic-embed-text)"
ml classify-features -labelled "$ROOT/labelled.jsonl" -base "$ROOT/base-questions.jsonl" -out "$ROOT/features.jsonl"

echo "==> Treino: CV agrupada 5-fold em 2022–2023, teste único em 2024"
ml classify-train -features "$ROOT/features.jsonl" -model "$ROOT/validity-model.json" -report "$ROOT/validity-report.json"

echo "==> Empacotando o modelo ENEM"
ml enem-model-pack -dir "$ROOT/enem" -classifier "$ROOT/validity-model.json" -out "$ROOT/enem-model.json.gz"

echo "==> Avaliação com e sem o modelo ENEM"
ml enem-eval -features "$ROOT/features.jsonl" -model "$ROOT/enem-model.json.gz" -out "$ROOT/enem-eval.json"

RUN="$ROOT/evals/enem/$(date +%Y-%m-%d)-train"
mkdir -p "$RUN"
cp "$ROOT/validity-report.json" "$ROOT/validity-model.json" "$ROOT/enem-eval.json" "$RUN/"
cat > "$RUN/NOTES.md" <<NOTES
# Treino do modelo ENEM, $(date +%Y-%m-%d)

- Logbook: $(git -C "$LOGBOOK_DIR" rev-parse HEAD)
- SHA-256 do enem-model.json.gz: $(sha256sum "$ROOT/enem-model.json.gz" | cut -d' ' -f1)
- Comando: ml/training/enem/train.sh
NOTES
echo "==> Pronto. Resultados congelados em ml/experiments/${RUN#$ROOT/}"

# Registro no MLflow (ml/dashboard/docker-compose.yml sobe o servidor em :5000).
if python3 -c "import mlflow" 2>/dev/null; then
  if python3 "$LOGBOOK_DIR/ml/mlflow/log_run.py" enem-train --dir "$ROOT" --name "enem-train-$(date +%Y-%m-%d)" \
       --artifact "$ROOT/enem-model.json.gz" --artifact "$ROOT/validity-model.json" --artifact "$RUN/NOTES.md"; then
    :
  else
    echo "aviso: não consegui registrar no MLflow (o servidor está no ar?)" >&2
  fi
else
  echo "dica: pip install -r ml/mlflow/requirements.txt para registrar a rodada no MLflow"
fi
