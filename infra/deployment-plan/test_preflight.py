import json
from pathlib import Path
import subprocess
import sys
import tempfile
import unittest

HERE = Path(__file__).resolve().parent


class PreflightTest(unittest.TestCase):
    def invoke(self, text, *args):
        with tempfile.TemporaryDirectory() as directory:
            path = Path(directory) / "inputs.json"
            path.write_text(text)
            return subprocess.run([sys.executable, HERE / "preflight.py", path, *args],
                                  capture_output=True, text=True)

    def test_worksheet(self):
        config = json.loads((HERE / "inputs.json").read_text())
        config["usage"]["egress_gib"] = 42
        result = self.invoke(json.dumps(config))
        self.assertEqual(result.returncode, 0, result.stderr)
        self.assertEqual(result.stdout, self.invoke(json.dumps(config, sort_keys=True)).stdout)
        plan = json.loads(result.stdout)
        self.assertIsNone(plan["monthly_total"])
        rows = {r["item"]: r for r in plan["monthly_cost_rows"]}
        self.assertEqual(rows.keys(), config["usage"].keys())
        self.assertEqual(rows["egress_gib"]["quantity"], 42)
        self.assertEqual(rows["egress_gib"]["unit"], "GiB")
        self.assertTrue(all(r["price_per_unit"] is None and r["subtotal"] is None
                            for r in rows.values()))

    def test_reject_unsafe_or_incomplete_inputs(self):
        sample = (HERE / "inputs.json").read_text()
        for field, value in [("provider", "chosen"), ("region", "chosen"), ("provision", 0),
                             ("forward_events", True), ("credential", "example"), ("usage", {})]:
            with self.subTest(field=field):
                config = json.loads(sample)
                config[field] = value
                self.assert_rejected(json.dumps(config))
        for invalid in ["", "[]", "{}", sample.replace("730", "-1"),
                        sample.replace("730", "true"), sample.replace("730", "0.5"),
                        sample.replace('"region":', '"region": null, "region":')]:
            self.assert_rejected(invalid)
        self.assert_rejected(sample, "--apply")

    def assert_rejected(self, sample, *args):
        result = self.invoke(sample, *args)
        self.assertEqual(result.returncode, 2, result.stderr)
        self.assertEqual(result.stdout, "")
