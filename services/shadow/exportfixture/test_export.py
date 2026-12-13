import json
from pathlib import Path
import subprocess
import sys
import unittest

from export import RECORDS


class ExportTest(unittest.TestCase):
    def test_serialized_evidence(self):
        run = subprocess.run(
            [sys.executable, "-I", Path(__file__).with_name("export.py")],
            capture_output=True, text=True, check=True,
        )
        self.assertEqual(run.stderr, "")
        expected = {
            "counts": {"total": 3, "selected": 1, "misses": 1},
            "scope": "synthetic-shadow",
            "safe_ids": ["fixture-run-001"],
        }
        self.assertEqual(run.stdout, json.dumps(expected, sort_keys=True) + "\n")
        for marker in ("FAKE_PRIVATE_SELECTOR", "FAKE_PRIVATE_LOG", "FAKE_PRIVATE_INPUT"):
            self.assertIn(marker, json.dumps(RECORDS))
            self.assertNotIn(marker, run.stdout)
