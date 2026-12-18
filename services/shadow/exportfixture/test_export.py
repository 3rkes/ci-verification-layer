from contextlib import redirect_stderr, redirect_stdout
from io import StringIO
import json
from pathlib import Path
import subprocess
import sys
import unittest
from unittest.mock import patch

import export
from export import RECORDS


class ExportTest(unittest.TestCase):
    def test_export_requires_boolean_evidence(self):
        marker = "FAKE_PRIVATE_VALUE"
        rows = tuple(
            {"selected": selected, "failed": failed, "input": marker}
            for selected in (False, True)
            for failed in (False, True)
        )
        with patch.object(export, "RECORDS", rows):
            result = export.evidence()
        self.assertEqual(result["counts"], {"total": 4, "selected": 2, "misses": 1})
        self.assertNotIn(marker, json.dumps(result))

        missing = object()
        for field in ("selected", "failed"):
            for value in (missing, None, 0, 1, 2, "", "false", marker):
                with self.subTest(field=field, value=value):
                    last = rows[-1].copy()
                    if value is missing:
                        del last[field]
                    else:
                        last[field] = value
                    output = StringIO()
                    with patch.object(export, "RECORDS", (*rows[:-1], last)):
                        with redirect_stdout(output), redirect_stderr(output):
                            with self.assertRaises(ValueError) as error:
                                export.evidence()
                    self.assertEqual(str(error.exception), "selected and failed must be booleans")
                    self.assertNotIn(marker, str(error.exception))
                    self.assertEqual(output.getvalue(), "")

    def test_invalid_record_container_cannot_export_zero_counts(self):
        marker = "FAKE_PRIVATE_CONTAINER"
        for records in ("", b"", {}, None, 0, set(), iter(RECORDS), {marker: marker}):
            with self.subTest(container=type(records).__name__):
                output = StringIO()
                with patch.object(export, "RECORDS", records):
                    with redirect_stdout(output), redirect_stderr(output):
                        with self.assertRaises(ValueError) as error:
                            export.evidence()
                self.assertEqual(str(error.exception), "records must be a list or tuple")
                self.assertEqual(output.getvalue(), "")

        for records in ([], (), list(RECORDS), RECORDS):
            with self.subTest(container=type(records).__name__, size=len(records)):
                with patch.object(export, "RECORDS", records):
                    counts = export.evidence()["counts"]
                expected = {"total": 3, "selected": 1, "misses": 1} if records else {
                    "total": 0, "selected": 0, "misses": 0
                }
                self.assertEqual(counts, expected)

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
