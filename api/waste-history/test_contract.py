"""Hand oracle for one offline draft fixture."""
import json
import unittest
from collections import defaultdict
from datetime import datetime
from pathlib import Path

START = "2026-11-01T00:00:00Z"
STOP = "2026-12-01T00:00:00Z"
SCOPE = dict(origin="synthetic", quantity="observed_job_seconds", provider="synthetic",
             repo="r", blob="afed28c20367ec4b3e35a30bf7068bef6f284b97",
             **{"from": START, "to": STOP})


def instant(value):
    return datetime.strptime(value, "%Y-%m-%dT%H:%M:%SZ")


# Independent fixture evidence. Only these two control captures have proof.
def synthetic_proof(case):
    rosters = {
        "verified-empty": set(),
        "three-jobs": {("w", "old", "first", job) for job in ("build", "missing", "reversed")},
    }
    return dict(capture_id=case, scope=SCOPE.copy(), roster=rosters[case],
                exhaustive=True, retention_verified=True)


def project(capture, proof=None):
    if capture["scope"] != SCOPE or capture["draft"] != "waste-history.v1-draft":
        raise ValueError("scope")
    if capture["price_model"] is not None:
        raise ValueError("unexpected price model")
    if capture["traversal"] == "complete" and capture["traversal_reason"] is not None:
        raise ValueError("unsupported traversal upgrade")
    records = defaultdict(list)
    for row in capture["deliveries"]:
        if instant(START) <= instant(row["start"]) < instant(STOP):
            records[tuple(row["id"])].append(row)
    if capture["traversal"] == "complete":
        if (proof is None or proof["capture_id"] != capture["capture_id"]
                or proof["scope"] != capture["scope"] or proof["roster"] != set(records)
                or proof["exhaustive"] is not True or proof["retention_verified"] is not True):
            raise ValueError("missing or unbound completion proof")
    timed = {}
    completed = 0
    for key, rows in records.items():
        values = set()
        completed += all(row["status"] == "completed" for row in rows)
        for row in rows:
            if row["duration_reason"] in ("missing_end", "invalid_interval"):
                if row["end"] is not None:
                    raise ValueError("unknown duration carries an end")
                values.add(None)
            else:
                if row["duration_reason"] is not None or row["end"] is None:
                    raise ValueError("invalid duration evidence")
                seconds = int((instant(row["end"]) - instant(row["start"])).total_seconds())
                if seconds < 0:
                    raise ValueError("unnormalized interval")
                values.add((row["start"], row["end"], seconds))
        if len(values) == 1 and None not in values:
            timed[key] = values.pop()[2]
    total = sum(timed.values())
    full = total if capture["traversal"] == "complete" and len(timed) == len(records) else None
    return set(records), timed, completed, total, full


class Contract(unittest.TestCase):
    def setUp(self):
        self.c = json.loads(Path(__file__).with_name("capture.json").read_text())
        self.rows = self.c["deliveries"]
        self.roster = {tuple(key) for key in self.c["expected_roster"]}

    def accept_roster(self, actual):
        self.assertEqual(actual, self.roster)

    def test_pinned(self):
        keys, timed, completed, total, full = project(self.c)
        self.accept_roster(keys)
        priced = {key for key in timed if self.c["price_model"] is not None}
        self.assertEqual((len(timed), len(priced), len(keys)), (2, 0, 4))
        self.assertEqual((len(self.rows), len(keys), completed), (5, 4, 4))
        self.assertEqual(timed, {("w","old","first","build"): 61, ("w","old","second","build"): 2})
        self.assertEqual((total, full, self.c["price_model"]), (63, None, None))
        self.assertEqual((self.c["traversal"], self.c["traversal_reason"]), ("partial", "invalid_interval"))
        self.assertEqual([(r["id"][-1], r["duration_reason"], r["end"]) for r in self.rows
                          if r["duration_reason"]], [("missing","missing_end",None),
                                                     ("reversed","invalid_interval",None)])

    def test_drop_unknown(self):
        for job in ("missing", "reversed"):
            keys, timed, _, total, _ = project(dict(self.c, deliveries=[
                r for r in self.rows if r["id"][-1] != job]))
            self.assertEqual((len(timed), len(keys), total), (2, 3, 63))
            with self.assertRaises(AssertionError):
                self.accept_roster(keys)

    def test_scope_and_window(self):
        for k, v in (("origin","live"), ("quantity","modeled"), ("repo","foreign")):
            with self.assertRaisesRegex(ValueError, "scope"):
                project(dict(self.c, scope=dict(SCOPE, **{k:v})))
        outside = [dict(self.rows[0], start=t) for t in (STOP, "2026-10-31T23:59:59Z")]
        self.assertEqual(project(dict(self.c, deliveries=self.rows + outside)), project(self.c))

    def test_unknown_cannot_carry_zero_or_reversed_end(self):
        for r in self.rows[-2:]:
            for end in (r["start"], "2026-10-31T23:59:59Z"):
                with self.assertRaisesRegex(ValueError, "unknown duration"):
                    project(dict(self.c, deliveries=[dict(r, end=end)]))

    def test_partial_even_when_all_observed_jobs_timed(self):
        with self.assertRaisesRegex(ValueError, "traversal upgrade"):
            project(dict(self.c, traversal="complete"))
        self.assertEqual(project(dict(self.c, deliveries=self.rows[:3]))[-2:], (63, None))

    def test_cleared_reason_requires_proof(self):
        claimed = dict(self.c, traversal="complete", traversal_reason=None)
        for rows in (self.rows, []):
            with self.assertRaisesRegex(ValueError, "completion proof"):
                project(dict(claimed, deliveries=rows))
        empty = dict(claimed, capture_id="verified-empty", deliveries=[])
        valid = synthetic_proof("verified-empty")
        for change in (dict(capture_id="other"), dict(scope={}), dict(roster={("other",)}),
                       dict(exhaustive=False), dict(retention_verified=False)):
            with self.assertRaisesRegex(ValueError, "completion proof"):
                project(empty, dict(valid, **change))

    def test_shifted_equal_duration_conflicts(self):
        original = self.rows[0]
        shifted = dict(original, start="2026-11-01T00:00:01Z", end="2026-11-01T00:01:02Z")
        for order in ([original, shifted], [shifted, original]):
            keys, timed, _, total, full = project(dict(self.c, deliveries=order + self.rows[2:]))
            self.accept_roster(keys)
            self.assertEqual((timed, total, full), ({tuple(self.rows[2]["id"]): 2}, 2, None))

    def test_empty(self):
        for state, reason, full in (("partial","unknown_retention",None), ("complete",None,0)):
            result = project(dict(self.c, capture_id="verified-empty", deliveries=[], expected_roster=[],
                                  traversal=state, traversal_reason=reason),
                             synthetic_proof("verified-empty") if state == "complete" else None)
            self.assertEqual(result, (set(), {}, 0, 0, full))

    def test_three_jobs_and_conflict_orders(self):
        a = dict(self.rows[0], end="2026-11-01T00:01:00Z")
        b = dict(self.rows[-2], end=START, duration_reason=None)
        c = self.rows[-1]
        capture = dict(self.c, capture_id="three-jobs", traversal="complete", traversal_reason=None)
        proof = synthetic_proof("three-jobs")
        # Separate exhaustive example with a genuinely absent end.
        c = dict(c, duration_reason="missing_end")
        base = project(dict(capture, deliveries=[a,b,c,a]), proof)
        self.assertEqual((len(base[0]),len(base[1]),base[3:]), (3,2,(60,None)))
        false_zero = project(dict(capture, deliveries=[a,b,dict(c,end=START,duration_reason=None)]), proof)
        self.assertEqual(false_zero[3:], (60,60))
        self.assertNotEqual(base, false_zero)
        seven = dict(b, end="2026-11-01T00:00:07Z")
        for order in ([b,seven], [seven,b]):
            result = project(dict(capture, deliveries=[a,c,*order]), proof)
            self.assertEqual((result[0],result[1],result[3:]), (base[0],{tuple(a["id"]):60},(60,None)))


if __name__ == "__main__":
    unittest.main()
