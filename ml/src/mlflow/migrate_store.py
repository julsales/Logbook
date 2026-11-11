"""Move o banco do MLflow de ml/experiments/mlflow para ml/mlruns.

O MLflow grava no banco o caminho absoluto dos artefatos de cada experimento,
rodada e versão de modelo. Copiar a pasta não basta: este script move a pasta
e troca o prefixo antigo pelo novo nessas colunas. Rode uma vez, da raiz do
Logbook:

    python3 ml/src/mlflow/migrate_store.py

Também move o banco de EXEMPLO (ml/experiments/mlflow-exemplo -> ml/mlruns/exemplo).
"""

import argparse
import shutil
import sqlite3
from pathlib import Path

# Colunas com caminhos de artefatos, por tabela (as que não existirem são puladas).
COLUMNS = {
    "experiments": ["artifact_location"],
    "runs": ["artifact_uri"],
    "model_versions": ["source", "storage_location"],
}


def rewrite(db: Path, old: Path, new: Path) -> int:
    """Troca o prefixo old por new nos caminhos gravados no banco. Devolve as linhas alteradas."""
    pairs = [(old.as_uri(), new.as_uri()), (str(old), str(new))]
    changed = 0
    with sqlite3.connect(db) as conn:
        for table, columns in COLUMNS.items():
            existing = {row[1] for row in conn.execute(f"PRAGMA table_info({table})")}
            for column in columns:
                if column not in existing:
                    continue
                for before, after in pairs:
                    cur = conn.execute(
                        f"UPDATE {table} SET {column} = ? || substr({column}, ?) WHERE substr({column}, 1, ?) = ?",
                        (after, len(before) + 1, len(before), before),
                    )
                    changed += cur.rowcount
    return changed


def migrate(old: Path, new: Path) -> None:
    if not old.exists():
        print(f"nada a mover: {old} não existe")
        return
    if new.exists() and any(new.iterdir()):
        raise SystemExit(f"{new} já tem arquivos; mova à mão para não misturar os bancos")
    new.parent.mkdir(parents=True, exist_ok=True)
    if new.exists():
        new.rmdir()
    shutil.move(str(old), str(new))
    db = new / "mlflow.db"
    if db.exists():
        print(f"{db}: {rewrite(db, old.resolve(), new.resolve())} caminhos atualizados")


def main(argv=None):
    ml = Path(__file__).resolve().parents[2]
    parser = argparse.ArgumentParser(description=__doc__.splitlines()[0])
    parser.add_argument("--ml", type=Path, default=ml, help="pasta ml/ do Logbook")
    args = parser.parse_args(argv)
    migrate(args.ml / "experiments" / "mlflow-exemplo", args.ml / "mlruns" / "exemplo")
    migrate(args.ml / "experiments" / "mlflow", args.ml / "mlruns")


if __name__ == "__main__":
    main()
