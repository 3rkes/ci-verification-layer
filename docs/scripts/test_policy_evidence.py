"""Run python3 docs/scripts/test_policy_evidence.py offline."""
import io
import json
import unittest
from unittest.mock import patch

from policy_evidence import main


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
        with patch("sys.stdin", io.StringIO(raw)), patch("sys.stdout", io.StringIO()) as out:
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
        d["runs"][0]["opened"] = False
        r = self.report(d)
        self.assertEqual(r["opening"], "unknown")
        self.assertEqual(r["first_observed"]["outcome"], "failure")
        self.assertEqual(r["ownership"], "unknown")

    def test_invalid(self):
        for key, value in [("trusted", 1), ("complete", False), ("fresh", False),
                           ("closes", []), ("closes", ["Closes #12"] * 2),
                           ("declared", "DOT-3"), ("pr_labels", ["owner:dot-3"] * 2),
                           ("issue_labels", ["owner:dot-3", "owner:dot-2"]),
                           ("issue_labels", []), ("runs", [])]:
            self.assertEqual(self.report(snapshot() | {key: value})["ownership"], "unknown")
        for key in snapshot():
            d = snapshot()
            del d[key]
            self.assertEqual(self.report(d)["ownership"], "unknown")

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

    def test_json(self):
        for raw in ["{", '{"x":1,"x":1}', "null"]:
            self.assertEqual(self.report(raw)["ownership"], "unknown")


if __name__ == "__main__":
    unittest.main()
