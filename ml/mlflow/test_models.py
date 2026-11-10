import json
import unittest
from pathlib import Path

from models import FEATURE_NAMES, ValidityClassifier


class ParityTest(unittest.TestCase):
    """O Python dá as mesmas previsões que o código Go do app."""

    def test_same_predictions_as_go(self):
        data = json.loads((Path(__file__).parent / "testdata" / "parity.json").read_text())
        self.assertEqual(len(data["models"]), 3)
        for m in data["models"]:
            c = ValidityClassifier(m["classifier"])
            self.assertEqual(m["classifier"]["featureNames"], FEATURE_NAMES)
            for x, p, inv in zip(data["features"], m["proba"], m["invalid"]):
                got_inv, got_p = c.invalid(x)
                self.assertAlmostEqual(got_p, p, places=12, msg=m["classifier"]["family"])
                self.assertEqual(got_inv, inv)


if __name__ == "__main__":
    unittest.main()
