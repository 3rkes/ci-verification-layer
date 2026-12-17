"""Run python3 docs/scripts/test_policy_evidence.py offline."""
import io
import json
import unittest
from unittest.mock import Mock, patch

from policy_evidence import MAX_BYTES, main


def snapshot():
    repo = "3rkes/ci-verification-layer"
    target = dict(repo=repo, pr=20, branch="dot-3/12-example", sha="a" * 40)
    return dict(expected=target, observed=target.copy(), trusted=True,
                fresh=True, complete=True, closes=["Closes #12"],
                issue=dict(repo=repo, number=12), title_prefix="[dot-3]",
                declared="dot-3", pr_labels=["owner:dot-3", "docs"],
                issue_labels=["owner:dot-3"],
                runs=[dict(revision=target.copy(), workflow="Policy", id=i,
                           time=100+i, opened=i == 1, outcome=result)
                      for i, result in enumerate(["failure", "success"], 1)])


class Evidence(unittest.TestCase):
    def report(self, data):
        raw = data if isinstance(data, str) else json.dumps(data)
        return self.stream(io.BytesIO(raw.encode()))

    def stream(self, source):
        with patch("sys.stdin", Mock(buffer=source)), patch("sys.stdout", io.StringIO()) as out:
            main()
            result = json.loads(out.getvalue())
        self.assertIs(result["authority"], False)
        return result

    def test_history(self):
        r = self.report(snapshot())
        self.assertEqual(r["ownership"], "agreement")
        self.assertEqual(r["opening"]["outcome"], "failure")
        self.assertEqual(r["failures"], [r["opening"]])
        self.assertEqual(r["latest"]["outcome"], "success")
        self.assertEqual(r["current_labels"]["pr_labels"], ["owner:dot-3", "docs"])

    def test_conflicts(self):
        for change in [dict(declared="dot-2"), dict(title_prefix="[dot-5]"),
                       dict(issue_labels=["owner:dot-4"]), dict(pr_labels=["owner:dot-1"]),
                       dict(closes=["Closes #13"], issue=dict(repo=snapshot()["expected"]["repo"], number=13))]:
            self.assertEqual(self.report(snapshot() | change)["ownership"], "disagreement")

    def test_unconfirmed(self):
        d = snapshot()
        d["declared"] = "dot-4"
        d["runs"][0]["opened"] = False
        r = self.report(d)
        self.assertEqual(r["opening"], "unknown")
        self.assertEqual(r["first_observed"]["outcome"], "failure")
        self.assertEqual(r["ownership"], "disagreement")

    def test_invalid(self):
        for key, value in [("trusted", 1), ("fresh", False),
                           ("closes", []), ("closes", ["Closes #12"] * 2),
                           ("declared", "DOT-3"), ("pr_labels", ["owner:dot-3"] * 2),
                           ("issue_labels", ["owner:dot-3", "owner:dot-2"]),
                           ("issue_labels", [])]:
            self.assertEqual(self.report(snapshot() | {key: value})["ownership"], "unknown")
        for key in snapshot():
            d = snapshot()
            del d[key]
            field = "history" if key in ("complete", "runs") else "ownership"
            self.assertEqual(self.report(d)[field], "unknown")

    def test_binding(self):
        for key, value in [("repo", "other/repo"), ("sha", "b"*40),
                           ("pr", 20.0), ("branch", "dot-3/12-other")]:
            d = snapshot()
            d["observed"][key] = value
            self.assertEqual(self.report(d)["ownership"], "unknown")
        for key, value in [("time", 101), ("id", 1), ("revision", {}),
                           ("workflow", "Other"), ("opened", True)]:
            d = snapshot()
            d["runs"][1][key] = value
            self.assertEqual(self.report(d)["latest"], "unknown")

    def test_duplicate_only(self):
        raw = json.dumps(snapshot())
        self.assertEqual(self.report(raw)["ownership"], "agreement")
        duplicate = '{"fresh":true,' + raw[1:]
        self.assertEqual(self.report(duplicate)["reason"], "duplicate key")

    def test_limit(self):
        raw = json.dumps(snapshot()).encode().ljust(MAX_BYTES)
        self.assertEqual(self.stream(io.BytesIO(raw))["ownership"], "agreement")
        source = io.BytesIO(raw + b"  ")
        self.assertEqual(self.stream(source)["reason"], "input too large")
        self.assertEqual(source.tell(), MAX_BYTES + 1)
        self.assertEqual(self.stream(io.BytesIO(b"\\xff"))["ownership"], "unknown")

    def test_read_error(self):
        source = Mock()
        source.read.side_effect = OSError("private detail")
        result = self.stream(source)
        source.read.assert_called_once_with(MAX_BYTES + 1)
        self.assertEqual(result["reason"], "stdin read failed")
        self.assertEqual(result["history"], "unknown")
        self.assertEqual(result["ownership"], "unknown")

    def test_current_independent(self):
        for change in (dict(complete=False), dict(runs=[]), dict(history_fresh=False)):
            r = self.report(snapshot() | change)
            self.assertEqual(r["current_labels"]["issue_labels"], ["owner:dot-3"])
            self.assertEqual(r["ownership"], "agreement")
            self.assertEqual(r["history"], "unknown")

    def test_history_independent(self):
        d = snapshot()
        d["runs"].append(dict(d["runs"][0], id=3, time=103, opened=False))
        del d["pr_labels"]
        base = "https://github.com/3rkes/ci-verification-layer/actions/runs/"
        for change in ({}, dict(pr_labels=["owner:dot-1", "owner:dot-2"]),
                       dict(pr_labels=["owner:dot-3"], labels_fresh=False)):
            r = self.report(d | change)
            self.assertEqual(r["ownership"], "unknown")
            self.assertEqual(r["opening"]["url"], base + "1")
            self.assertEqual(r["latest"]["url"], base + "3")
            self.assertEqual([x["url"] for x in r["failures"]], [base+"1", base+"3"])
            self.assertEqual(r["history"][1]["url"], base + "2")

    def test_json(self):
        for raw in ["{", '{"x":1,"x":1}', "null"]:
            self.assertEqual(self.report(raw)["ownership"], "unknown")


if __name__ == "__main__":
    unittest.main()
