#!/usr/bin/env python3
"""Registra no MLflow um treino ou uma avaliação da trilha de ML.

Os comandos de ML (Go e Python) continuam escrevendo seus relatórios JSON em
ml/experiments/. Este script lê esses relatórios e cria uma rodada no MLflow:
números viram métricas, textos viram parâmetros e os arquivos vão como
artefatos. Assim o histórico de rodadas fica no MLflow sem mudar o código do app.

Uso (com o servidor do ml/docker-compose.yml no ar):
  python3 ml/mlflow/log_run.py enem-train
  python3 ml/mlflow/log_run.py socratic-eval --artifact ml/experiments/socratic-blind.csv

O servidor padrão é http://127.0.0.1:5000 (mude com MLFLOW_TRACKING_URI).
"""

import argparse
import json
import os
import re
import subprocess
import sys
from pathlib import Path

ROOT = Path(__file__).resolve().parents[1] / "experiments"

# Cada tipo de rodada: experimento do MLflow e relatórios lidos de ml/experiments/.
KINDS = {
    "derive": ("logbook-derivadas", ["derive-report.json"]),
    "labels": ("logbook-rotulagem", ["label-agreement.json"]),
    "enem-train": ("logbook-modelo-enem", ["validity-report.json", "enem-eval.json"]),
    "enem-eval": ("logbook-modelo-enem", ["enem-eval.json"]),
    "socratic-train": ("logbook-modelo-socratico", ["socratic-train.json", "socratic-plausibility.json",
                                                    "socratic-data-stats.json"]),
    "socratic-eval": ("logbook-modelo-socratico", ["socratic-eval.json"]),
    "rag": ("logbook-rag", ["rag-report.json"]),
    "bench": ("logbook-desempenho", ["bench.json"]),
}

# Campos que identificam um item de lista (por exemplo, uma família de modelo).
LIST_KEYS = ("family", "model", "split", "name", "area")


def _key(part):
    return re.sub(r"[^0-9A-Za-z_\-. /:]", "_", str(part))


def flatten(value, prefix=""):
    """Achata um relatório em (métricas, parâmetros).

    Números e booleanos viram métricas (booleano = 0/1); textos viram parâmetros.
    Itens de lista são nomeados pelos campos de LIST_KEYS que tiverem, ou pelo índice.
    """
    metrics, params = {}, {}

    def walk(v, path):
        if isinstance(v, bool):
            metrics[path] = float(v)
        elif isinstance(v, (int, float)):
            metrics[path] = float(v)
        elif isinstance(v, str):
            params[path] = v
        elif isinstance(v, dict):
            for k, sub in v.items():
                walk(sub, f"{path}.{_key(k)}" if path else _key(k))
        elif isinstance(v, list):
            if v and all(not isinstance(x, (dict, list)) for x in v):
                params[path] = ",".join(str(x) for x in v)[:500]
                return
            for i, sub in enumerate(v):
                name = str(i)
                if isinstance(sub, dict):
                    ids = [_key(sub[k]) for k in LIST_KEYS if isinstance(sub.get(k), str) and sub[k]]
                    if ids:
                        name = "/".join(ids)
                walk(sub, f"{path}.{name}" if path else name)

    walk(value, prefix)
    return metrics, params


def git_commit():
    try:
        return subprocess.check_output(["git", "rev-parse", "HEAD"], cwd=ROOT.parent.parent,
                                       stderr=subprocess.DEVNULL, text=True).strip()
    except (OSError, subprocess.CalledProcessError):
        return ""


def main(argv=None):
    p = argparse.ArgumentParser(description=__doc__, formatter_class=argparse.RawDescriptionHelpFormatter)
    p.add_argument("kind", choices=sorted(KINDS))
    p.add_argument("--dir", default=str(ROOT), help="pasta com os relatórios (padrão: ml/experiments)")
    p.add_argument("--name", help="nome da rodada no MLflow")
    p.add_argument("--artifact", action="append", default=[], help="arquivo ou pasta extra para anexar")
    args = p.parse_args(argv)

    import mlflow  # só aqui, para os testes não dependerem do MLflow

    experiment, files = KINDS[args.kind]
    base = Path(args.dir)
    reports = [base / f for f in files if (base / f).is_file()]
    if not reports:
        sys.exit(f"erro: nenhum relatório de {args.kind} em {base} ({', '.join(files)})")

    mlflow.set_tracking_uri(os.environ.get("MLFLOW_TRACKING_URI", "http://127.0.0.1:5000"))
    mlflow.set_experiment(experiment)
    with mlflow.start_run(run_name=args.name or args.kind):
        tags = {"logbook.kind": args.kind, "logbook.commit": git_commit()}
        for path in reports:
            data = json.loads(path.read_text(encoding="utf-8"))
            metrics, params = flatten(data, path.stem)
            # Todo resultado diz se o dado é real ou sintético (requisito da proposta).
            for flag in ("synthetic", "real"):
                if f"{path.stem}.{flag}" in metrics:
                    tags["logbook.dados"] = "sintético" if (metrics[f"{path.stem}.{flag}"] == 1) == (flag == "synthetic") else "real"
            for k, v in params.items():
                mlflow.log_param(k[:250], v[:6000])
            mlflow.log_metrics({k[:250]: v for k, v in metrics.items()})
            mlflow.log_artifact(str(path), "relatorios")
        for extra in args.artifact:
            e = Path(extra)
            (mlflow.log_artifacts if e.is_dir() else mlflow.log_artifact)(str(e), e.name if e.is_dir() else "anexos")
        mlflow.set_tags(tags)
        print(f"rodada registrada no MLflow: experimento {experiment}, {len(reports)} relatório(s)")


if __name__ == "__main__":
    main()
