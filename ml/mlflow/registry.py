#!/usr/bin/env python3
"""Model Registry dos dois modelos do Logbook: versões, promoção e previsão.

Segue o fluxo da atividade de versionamento da disciplina:
  melhor     escolhe a melhor rodada de treino de um modelo
  registrar  registra o modelo dessa rodada (nova versão no Registry)
  promover   leva uma versão a Staging ou Production, só se passar na regra
  versoes    lista as versões com estágio, rodada e métricas
  prever     carrega models:/<nome>/Production e prevê (o cliente nunca muda)

Regras de promoção (metas de specs/features/ml-track.md):
  ENEM      Staging:    supera os baselines no teste 2024 e recall da classe inválida ≥ 0,80
            Production: além disso, serve menos questões inválidas com o modelo do que sem
  socrático Staging:    plausibilidade do SocraticChat ≥ 0,60
            Production: além disso, avaliação com e sem com McNemar p < 0,05 a favor do modelo

Uso:
  python3 ml/mlflow/registry.py registrar enem
  python3 ml/mlflow/registry.py promover enem 1 Production
  python3 ml/mlflow/registry.py prever enem ml/experiments/features.jsonl
"""

import argparse
import json
import sys

from common import ENEM_MODEL, SOCRATIC_MODEL, setup

MODELS = {
    "enem": {"name": ENEM_MODEL, "experiment": "logbook-modelo-enem", "kind": "enem-train", "metric": "teste_f1"},
    "socratico": {"name": SOCRATIC_MODEL, "experiment": "logbook-modelo-socratico", "kind": "socratic-train",
                  "metric": "plausibilidade"},
}


def rule(model, stage, metrics):
    """Devolve (passou, motivo) para levar uma versão ao estágio."""
    m = metrics
    if model == "enem":
        checks = [("supera os baselines no teste 2024", m.get("supera_baselines") == 1),
                  ("recall da classe inválida ≥ 0,80", m.get("atinge_recall") == 1)]
        if stage == "Production":
            com, sem = m.get("invalidas_servidas_com_modelo"), m.get("invalidas_servidas_sem_modelo")
            checks.append(("serve menos inválidas com o modelo do que sem",
                           com is not None and sem is not None and com < sem))
    else:
        checks = [("plausibilidade ≥ 0,60", m.get("plausibilidade", 0) >= 0.60)]
        if stage == "Production":
            p, com, sem = m.get("mcnemar_p"), m.get("turno_valido_com_modelo"), m.get("turno_valido_sem_modelo")
            checks.append(("McNemar p < 0,05 a favor do modelo",
                           p is not None and p < 0.05 and com is not None and sem is not None and com > sem))
    failed = [name for name, ok in checks if not ok]
    return not failed, "ok" if not failed else "falhou: " + "; ".join(failed)


def best_run(mlflow, model):
    """Q1: a rodada de treino com a melhor métrica do modelo."""
    spec = MODELS[model]
    exp = mlflow.get_experiment_by_name(spec["experiment"])
    if exp is None:
        sys.exit(f"erro: experimento {spec['experiment']} vazio; rode log_run.py {spec['kind']}")
    runs = mlflow.search_runs([exp.experiment_id], filter_string=f"tags.`logbook.kind` = '{spec['kind']}'",
                              order_by=[f"metrics.{spec['metric']} DESC"], max_results=1)
    if runs.empty:
        sys.exit(f"erro: nenhuma rodada {spec['kind']} em {spec['experiment']}")
    return runs.iloc[0]


def run_metrics(client, model, run_id):
    """Métricas da rodada de treino e, para a promoção, da última avaliação com e sem."""
    metrics = dict(client.get_run(run_id).data.metrics)
    if model == "socratico":
        import mlflow

        exp = mlflow.get_experiment_by_name(MODELS[model]["experiment"])
        ev = mlflow.search_runs([exp.experiment_id], filter_string="tags.`logbook.kind` = 'socratic-eval'",
                                order_by=["start_time DESC"], max_results=1)
        if not ev.empty:
            for k in ("mcnemar_p", "turno_valido_com_modelo", "turno_valido_sem_modelo"):
                if f"metrics.{k}" in ev.columns:
                    metrics[k] = ev.iloc[0][f"metrics.{k}"]
    return metrics


def main(argv=None):
    p = argparse.ArgumentParser(description=__doc__, formatter_class=argparse.RawDescriptionHelpFormatter)
    sub = p.add_subparsers(dest="cmd", required=True)
    for cmd in ("melhor", "registrar", "versoes"):
        sub.add_parser(cmd).add_argument("modelo", choices=MODELS)
    pr = sub.add_parser("promover")
    pr.add_argument("modelo", choices=MODELS)
    pr.add_argument("versao")
    pr.add_argument("estagio", choices=["Staging", "Production"])
    pv = sub.add_parser("prever")
    pv.add_argument("modelo", choices=MODELS)
    pv.add_argument("entrada", help="features.jsonl (enem) ou CSV com enunciado,aluno (socrático)")
    pv.add_argument("--estagio", default="Production")
    args = p.parse_args(argv)

    mlflow = setup()
    from mlflow import MlflowClient

    client = MlflowClient()
    spec = MODELS[args.modelo]

    if args.cmd == "melhor":
        run = best_run(mlflow, args.modelo)
        print(f"{run.run_id}  {spec['metric']}={run.get('metrics.' + spec['metric'])}")
    elif args.cmd == "registrar":
        run = best_run(mlflow, args.modelo)
        version = mlflow.register_model(f"runs:/{run.run_id}/modelo", spec["name"])
        print(f"{spec['name']} versão {version.version} (rodada {run.run_id})")
    elif args.cmd == "promover":
        version = client.get_model_version(spec["name"], args.versao)
        ok, why = rule(args.modelo, args.estagio, run_metrics(client, args.modelo, version.run_id))
        if not ok:
            sys.exit(f"não promovi a versão {args.versao} para {args.estagio}: {why}")
        client.transition_model_version_stage(spec["name"], args.versao, args.estagio,
                                              archive_existing_versions=args.estagio == "Production")
        client.set_model_version_tag(spec["name"], args.versao, "regra_de_promocao", why)
        print(f"{spec['name']} versão {args.versao} agora em {args.estagio}")
    elif args.cmd == "versoes":
        for v in sorted(client.search_model_versions(f"name='{spec['name']}'"), key=lambda v: int(v.version)):
            m = client.get_run(v.run_id).data.metrics
            print(f"v{v.version}  {v.current_stage:<10}  rodada {v.run_id}  {spec['metric']}={m.get(spec['metric'])}")
    elif args.cmd == "prever":
        import pandas as pd

        model = mlflow.pyfunc.load_model(f"models:/{spec['name']}/{args.estagio}")
        if args.modelo == "enem":
            with open(args.entrada, encoding="utf-8") as f:
                rows = [json.loads(line) for line in f if line.strip()]
            out = model.predict(pd.DataFrame({"features": [r["features"] for r in rows]}))
            out.insert(0, "itemId", [r.get("itemId", "") for r in rows])
        else:
            out = pd.DataFrame({"pergunta": model.predict(pd.read_csv(args.entrada))})
        print(out.to_csv(index=False), end="")


if __name__ == "__main__":
    main()
