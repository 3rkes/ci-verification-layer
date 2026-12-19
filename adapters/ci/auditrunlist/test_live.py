import contextlib
from email.message import Message
import io
import json
from pathlib import Path
import runpy
import ssl
import subprocess
import sys
import tempfile
import unittest
from unittest.mock import MagicMock, patch

ROOT = Path(__file__).resolve().parents[3]
sys.path.insert(0, str(ROOT))
from services.ingest.auditoperator import audit, live
from adapters.ci.auditrunlist import cli

CLOCK = 1900000000
RESET = CLOCK + 1200
REPO = "synthetic/test"
PATH = "/repos/synthetic/test/actions/runs?created=2026-11-18T16%3A55%3A00Z..2026-12-18T16%3A54%3A59Z&per_page=100&page="


def response(body, status=200):
    reply = MagicMock(status=status, headers=Message(), length=0)
    reply.__enter__.return_value = reply
    reply.read.return_value = json.dumps(body).encode()
    return reply


def opening(left=50):
    return response(dict(resources=dict(core=dict(limit=60, remaining=left, reset=RESET))))


def page(n=1, total=1, **changes):
    rows = []
    for i in range((n - 1) * 100, min(total, n * 100)):
        row = dict(id=i + 1, created_at=audit.START, run_attempt=2,
                   repository=dict(full_name=REPO, private=False),
                   actor="discard", head_branch="discard", head_commit="discard")
        row.update(changes)
        rows.append(row)
    reply = response(dict(total_count=total, workflow_runs=rows))
    for key, value in dict(Resource="core", Limit=60, Remaining=50-n, Reset=RESET).items():
        reply.headers["X-RateLimit-" + key] = str(value)
    if total > n * 100:
        reply.headers["Link"] = f'<https://api.github.com{PATH}{n+1}>; rel="next"'
    return reply


class Transport(unittest.TestCase):
    def setUp(self):
        folder = tempfile.TemporaryDirectory()
        self.addCleanup(folder.cleanup)
        self.folder = Path(folder.name)
        self.enterContext(patch("socket.socket", side_effect=AssertionError))
        self.connect = self.enterContext(patch("http.client.HTTPSConnection"))
        self.enterContext(patch("time.time", return_value=CLOCK))

    def invoke(self, *responses, status=1, repo=REPO):
        self.connect.reset_mock()
        self.connect.return_value.getresponse.side_effect = responses
        target = self.folder / str(len(list(self.folder.iterdir())))
        argv = [live.__file__, "--live", "--approved-public", repo, str(target)]
        out = io.StringIO()
        with patch.object(sys, "argv", argv), patch.object(sys, "path", sys.path.copy()), \
                contextlib.redirect_stdout(out), contextlib.redirect_stderr(out), \
                self.assertRaises(SystemExit) as exit_info:
            runpy.run_path(live.__file__, run_name="__main__")
        self.assertEqual(exit_info.exception.code, status)
        self.assertEqual(out.getvalue(), "")
        self.assertEqual(self.connect.call_count, len(responses))
        if status == 2:
            self.assertFalse(target.exists())
            return
        self.assertEqual(target.stat().st_mode & 0o777, 0o600)
        result = json.loads(target.read_text())
        self.assertEqual(result["attempts"], len(responses))
        if status:
            self.assertEqual(result["inputs"], dict(runs=None, runs_with_retries=None))
        return result

    def test_anonymous_transport_boundary(self):
        self.invoke(opening(), page(total=101), page(2, 101), status=0)
        for call in self.connect.call_args_list:
            self.assertEqual(call.args, ("api.github.com",))
            context = call.kwargs["context"]
            self.assertTrue(context.check_hostname)
            self.assertEqual(context.verify_mode, ssl.CERT_REQUIRED)
        calls = self.connect.return_value.request.call_args_list
        self.assertEqual([c.args for c in calls], [
            ("GET", "/rate_limit"), ("GET", PATH+"1"), ("GET", PATH+"2")])
        for call in calls:
            self.assertEqual(call.kwargs, dict(headers={"User-Agent": "audit-operator"}))
        for repo in ("a/..", "a/b?x", "a/b/c", "a/b\na/c", "a/%2f", "a@b/c"):
            self.invoke(repo=repo, status=2)
        bad = page(total=101)
        bad.headers.replace_header("Link", '<https://example.invalid/>; rel="next"')
        self.invoke(opening(), bad)
        rewritten = page(total=101)
        rewritten.headers.replace_header("Link", rewritten.headers["Link"].replace(
            "/repos/synthetic/test/", "/repositories/123/"))
        partial = self.invoke(opening(), rewritten)
        self.assertEqual(partial["code"], "scope")
        self.assertFalse(partial["complete"])
        self.assertEqual(partial["after"], [60, 49, RESET])
        missing = page(total=101)
        del missing.headers["Link"]
        self.invoke(opening(), missing)
        self.invoke(opening(), page(repository=dict(full_name="synthetic/other", private=False)))
        for status in (301, 302, 307, 403, 429, 500):
            self.invoke(opening(), response({}, status))
        self.invoke(opening(), page(created_at=audit.END))
        self.invoke(opening(), page(repository=dict(full_name=REPO, private=True)))

    def test_live_dispatch_budget(self):
        pages = [page(n, 600) for n in range(1, 7)]
        result = self.invoke(opening(), *pages, status=0)
        self.assertEqual(result["after"], [60, 44, RESET])
        self.assertEqual(result["primary_debits_observed"], 6)
        failed = self.invoke(opening(), *pages[:-1], TimeoutError("discard"))
        self.assertEqual(failed["after"], [60, 45, RESET])
        self.invoke(TimeoutError())
        self.invoke(response({}))
        self.invoke(opening(12))
        exact = page(total=101)
        exact.headers.replace_header("X-RateLimit-Remaining", "12")
        self.invoke(opening(13), exact)
        self.assertEqual(self.invoke(opening(), page(total=0), status=0)["inputs"],
                         dict(runs=0, runs_with_retries=None))
        self.invoke(opening(), page(total=601))
        for field, value in (("Reset", CLOCK), ("Reset", RESET+1), ("Limit", 61),
                             ("Remaining", 50), ("Remaining", 11), ("Resource", "other")):
            bad = page(total=101)
            bad.headers.replace_header("X-RateLimit-"+field, str(value))
            self.invoke(opening(), bad)
        bad = page(total=101)
        del bad.headers["X-RateLimit-Remaining"]
        self.invoke(opening(), bad)

    def test_live_projection_and_default_off(self):
        for args in ([], ["--live"], ["--fixture", "sample", REPO, "unused"]):
            self.assertEqual(cli.main(args), 2)
        self.connect.assert_not_called()
        proc = subprocess.run([sys.executable, "-I", "-B", live.__file__],
                              capture_output=True, timeout=3)
        self.assertEqual((proc.returncode, proc.stdout, proc.stderr), (2, b"", b""))
        self.folder.chmod(0o755)
        self.invoke(status=2)
        self.folder.chmod(0o700)
        with patch("os.path.samestat", return_value=False):
            self.invoke(status=2)
        self.invoke(opening(), page(run_attempt=None))
        self.assertEqual(self.invoke(opening(), page(), status=0), dict(
            before=[60, 50, RESET], after=[60, 49, RESET], attempts=2,
            primary_debits_observed=1, inputs=dict(runs=1, runs_with_retries=1),
            complete=True, code="complete"))

    def rejected(self, code, *responses):
        result = self.invoke(*responses)
        self.assertEqual(result["code"], code)
        self.assertFalse(result["complete"])
        self.assertEqual(self.connect.return_value.request.call_count, len(responses))
        if len(responses) == 2:
            self.assertIsNone(result["after"])
            self.assertIsNone(result["primary_debits_observed"])
        self.assertNotIn("discard", json.dumps(result))
        return result

    def test_missing_and_duplicate_quota_headers(self):
        for field in ("Resource", "Limit", "Remaining", "Reset"):
            key = "X-RateLimit-" + field
            with self.subTest(field=field, problem="missing"):
                bad = page()
                del bad.headers[key]
                self.rejected("quota_header_missing", opening(), bad)
            with self.subTest(field=field, problem="duplicate"):
                bad = page()
                bad.headers[key.lower()] = bad.headers[key]
                self.rejected("quota_header_duplicate", opening(), bad)

    def test_non_core_resource(self):
        bad = page()
        bad.headers.replace_header("X-RateLimit-Resource", "discard")
        self.rejected("quota_non_core", opening(), bad)

    def test_malformed_quota_headers(self):
        for field, value in (("Resource", "core, core"), ("Limit", "discard"),
                             ("Remaining", "-1"), ("Reset", "1" * 13)):
            with self.subTest(field=field):
                bad = page()
                bad.headers.replace_header("X-RateLimit-" + field, value)
                self.rejected("quota_header_malformed", opening(), bad)

    def test_full_opening_first_page_forward_reset(self):
        bad = page(total=101)
        bad.headers.replace_header("X-RateLimit-Remaining", "59")
        bad.headers.replace_header("X-RateLimit-Reset", str(RESET + 1))
        self.rejected("quota_first_reset_forward", opening(60), bad)

    def test_reset_rollback(self):
        bad = page()
        bad.headers.replace_header("X-RateLimit-Reset", str(RESET - 1))
        self.rejected("quota_reset_rollback", opening(), bad)

    def test_changed_limit(self):
        bad = page()
        bad.headers.replace_header("X-RateLimit-Limit", "61")
        self.rejected("quota_limit_changed", opening(), bad)

    def test_unchanged_and_increasing_remaining(self):
        for left in (50, 51):
            with self.subTest(left=left):
                bad = page()
                bad.headers.replace_header("X-RateLimit-Remaining", str(left))
                self.rejected("quota_remaining_nondecreasing", opening(), bad)

    def test_later_reset_drift(self):
        bad = page(2, 201)
        bad.headers.replace_header("X-RateLimit-Reset", str(RESET + 1))
        result = self.rejected("quota_reset_drift", opening(), page(total=201), bad)
        self.assertEqual(result["after"], [60, 49, RESET])
        self.assertEqual(result["primary_debits_observed"], 1)

    def test_unlisted_provider_reason_is_redacted(self):
        self.rejected("error", opening(), audit.Stop("quota_discard"))
