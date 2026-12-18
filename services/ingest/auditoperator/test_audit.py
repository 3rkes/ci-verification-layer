import ast
import contextlib
import io
import json
from pathlib import Path
import subprocess
import sys
import tempfile
import unittest
from unittest.mock import Mock, patch

import audit


class Operator(unittest.TestCase):
    def setUp(self):
        folder = tempfile.TemporaryDirectory()
        self.addCleanup(folder.cleanup)
        self.folder = Path(folder.name)
        self.source = self.folder / "list"
        self.source.write_text("fixture.invalid/alpha\nFIXTURE.INVALID/alpha\n")
        self.target = self.folder / "result"

    def cli(self, *args, status=2):
        proc = subprocess.run(
            [sys.executable, "-I", "-B", audit.__file__, *args],
            capture_output=True, text=True, timeout=3,
        )
        self.assertEqual(proc.returncode, status, proc.stderr)
        if status == 2:
            self.assertEqual(proc.stdout, "")
            self.assertIn(proc.stderr, ("fixture_required\n", "invalid_local_input_or_output\n"))
            return
        self.assertEqual(proc.stderr, "")
        self.assertEqual(proc.stdout, self.target.read_text())
        self.target.unlink()
        return json.loads(proc.stdout)

    def check(self, case, code, attempts, known=True):
        complete = code in ("complete", "empty")
        result = self.cli("--fixture", case, self.source, self.target, status=int(not complete))
        self.assertEqual(result, dict(
            fixture=True, code=code, attempts=attempts, complete=complete,
            quota_known=known, inputs=result["inputs"],
        ))
        if not complete:
            self.assertEqual(result["inputs"], dict(runs=None, runs_with_retries=None))
        return result["inputs"]

    def test_operator_scope(self):
        observed = []

        def capture(repo, case):
            for response in audit.script(repo, case):
                observed.append(response[0])
                yield response

        with contextlib.redirect_stdout(io.StringIO()):
            self.assertEqual(audit.main(["--fixture", "six", self.source, self.target], capture), 0)
        quota = ("GET", "/rate_limit")
        self.assertEqual(observed, [quota] + [
            ("GET", "/repos/fixture.invalid/alpha/actions/runs",
             "2026-11-18T16:55:00Z", "2026-12-18T16:55:00Z", page, 100)
            for page in range(1, 7)
        ] + [quota])
        self.target.unlink()
        self.check("boundary", "scope", 2)
        self.check("scope", "scope", 2)
        self.check("six", "complete", 8)
        for content in ("", "discard", "fixture.invalid/alpha\nfixture.invalid/beta"):
            self.source.write_text(content)
            self.cli("--fixture", "sample", self.source, self.target)
            self.assertFalse(self.target.exists())

    def test_operator_ledger(self):
        for case, code, attempts, known in [
            ("exact", "complete", 3, True),
            ("pre-unknown", "quota_unknown", 1, False),
            ("reserve", "reserve", 1, True),
            ("mid-stop", "reserve", 2, True),
            ("no-post", "reserve", 2, True),
            ("unknown", "quota_unknown", 2, False),
            ("expired", "quota_unknown", 2, False),
            ("truncated", "truncated", 7, True),
            ("pagination", "pagination", 2, True),
            ("post-error", "error", 3, False),
            *[(c, c, 2, False) for c in ("denied", "error", "redirect", "throttle")],
        ]:
            with self.subTest(case=case):
                self.check(case, code, attempts, known)

    def test_operator_projection(self):
        self.assertEqual(self.check("sample", "complete", 3), dict(runs=1, runs_with_retries=1))
        self.assertEqual(self.check("empty", "empty", 3), dict(runs=0, runs_with_retries=None))
        self.check("missing", "missing", 2)
        args = ["--fixture", "sample", self.source, self.target]
        for unavailable in (patch.object(audit.os, "supports_dir_fd", set()),
                            patch.object(audit.os.path, "samestat", return_value=False)):
            with unavailable, contextlib.redirect_stderr(io.StringIO()) as errors:
                self.assertEqual(audit.main(args), 2)
            self.assertEqual(errors.getvalue(), "invalid_local_input_or_output\n")
            self.assertFalse(self.target.exists())
        self.cli(*args[:-1], self.folder / "missing" / "result")
        self.assertFalse((self.folder / "missing").exists())
        self.target.write_text("preserve")
        self.cli("--fixture", "sample", self.source, self.target)
        self.assertEqual(self.target.read_text(), "preserve")
        link = self.folder / "checkout"
        link.symlink_to(audit.ROOT)
        self.cli("--fixture", "sample", self.source, link / "discard")
        self.cli("--fixture", "sample", self.folder / "discard", self.target)

    def test_operator_no_live_transport(self):
        tree = ast.parse(Path(audit.__file__).read_text())
        modules = set()
        for node in ast.walk(tree):
            if isinstance(node, ast.Import):
                modules.update(alias.name for alias in node.names)
            if isinstance(node, ast.ImportFrom):
                modules.add(node.module)
        self.assertEqual(modules, {"json", "os", "sys", "pathlib"})
        forbidden = Mock(side_effect=AssertionError)
        for args in ([], ["--live", "sample", self.source, self.target],
                     ["--fixture", "discard", self.source, self.target],
                     ["--fixture", "sample", self.source]):
            self.cli(*args)
            with contextlib.redirect_stderr(io.StringIO()):
                self.assertEqual(audit.main(args, forbidden), 2)
        forbidden.assert_not_called()
        self.assertFalse(self.target.exists())
