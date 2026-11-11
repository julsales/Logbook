import sqlite3
import tempfile
import unittest
from pathlib import Path

import migrate_store


class MigrateStoreTest(unittest.TestCase):
    def test_moves_store_and_rewrites_artifact_paths(self):
        with tempfile.TemporaryDirectory() as tmp:
            ml = Path(tmp).resolve()
            old = ml / "experiments" / "mlflow"
            (old / "artifacts").mkdir(parents=True)
            with sqlite3.connect(old / "mlflow.db") as conn:
                conn.execute("CREATE TABLE experiments (artifact_location TEXT)")
                conn.execute("CREATE TABLE runs (artifact_uri TEXT)")
                conn.execute("CREATE TABLE model_versions (source TEXT)")
                conn.execute("INSERT INTO experiments VALUES (?)", ((old / "artifacts" / "enem").as_uri(),))
                conn.execute("INSERT INTO runs VALUES (?)", ((old / "artifacts" / "enem" / "r1").as_uri(),))
                conn.execute("INSERT INTO model_versions VALUES (?)", ("models:/m/1",))

            migrate_store.main(["--ml", str(ml)])

            new = ml / "mlruns"
            self.assertFalse(old.exists())
            with sqlite3.connect(new / "mlflow.db") as conn:
                self.assertEqual(conn.execute("SELECT artifact_location FROM experiments").fetchone()[0],
                                 (new / "artifacts" / "enem").as_uri())
                self.assertEqual(conn.execute("SELECT artifact_uri FROM runs").fetchone()[0],
                                 (new / "artifacts" / "enem" / "r1").as_uri())
                self.assertEqual(conn.execute("SELECT source FROM model_versions").fetchone()[0], "models:/m/1")


if __name__ == "__main__":
    unittest.main()
