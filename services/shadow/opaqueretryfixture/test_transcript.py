"""Offline fixture for one synthetic stored decision and its bound PR."""
import unittest

SELECTED = "civ_" + "1" * 32
OMITTED = "civ_" + "2" * 32
PR = ("example/widgets", 17)
HEAD = "b" * 40
# Independent completion evidence lists every expected execution per CI attempt.
EXPECTED = {
    "01": {(SELECTED, 1), (OMITTED, 1), (OMITTED, 2)},
    "1": {(SELECTED, 1), (OMITTED, 1)},
}


def stored(run_attempt, case, ordinal, result, second):
    return dict(version="test-events.v1", repo=PR[0], head_sha=HEAD,
                runner="pytest", run_id="run-11", run_attempt_id=run_attempt,
                test_id=case, test_attempt=ordinal, result=result,
                observed_at=f"2026-11-01T10:00:{second:02d}Z", duration_ms=25)


REQUIRED_FIELDS = {"version", "repo", "head_sha", "runner", "run_id", "run_attempt_id",
                   "test_id", "test_attempt", "result", "observed_at", "duration_ms"}
ERROR = stored("01", OMITTED, 1, "error", 0)
TRANSCRIPT = [
    ERROR, ERROR.copy(), stored("01", OMITTED, 2, "passed", 1),
    stored("1", OMITTED, 1, "failed", 2),
    stored("01", SELECTED, 1, "failed", 3),
    stored("1", SELECTED, 1, "passed", 4),
]


def compare(rows, completed):
    seen = {}
    conflicts = set()
    valid = True
    for row in rows:
        if (not isinstance(row, dict) or not REQUIRED_FIELDS.issubset(row)
                or row["version"] != "test-events.v1"):
            valid = False
            continue
        attempt = row["run_attempt_id"]
        case = row["test_id"]
        ordinal = row["test_attempt"]
        key = (attempt, case, ordinal)
        scope = (row["repo"], row["head_sha"], row["runner"], row["run_id"])
        if (scope != (PR[0], HEAD, "pytest", "run-11")
                or not isinstance(attempt, str) or not isinstance(case, str)
                or type(ordinal) is not int
                or (case, ordinal) not in EXPECTED.get(attempt, ())
                or row["result"] not in ("error", "failed", "passed", "skipped")):
            valid = False
            continue
        if seen.setdefault(key, row) != row:
            conflicts.add(key)

    misses = {key for key, row in seen.items()
              if key not in conflicts and row["test_id"] == OMITTED
              and row["result"] in {"error", "failed"}}
    report = {"omitted_failure_lower_bound": len(misses)}
    expected = {(a, case, n) for a, cases in EXPECTED.items() for case, n in cases}
    try:
        attempts = set(completed)
    except TypeError:
        return misses, report
    if valid and not conflicts and attempts == EXPECTED.keys() and seen.keys() == expected:
        report.update(comparison_prs=1, affected_prs=int(bool(misses)))
    return misses, report


class StoredTranscript(unittest.TestCase):
    first = ("01", OMITTED, 1)
    second = ("1", OMITTED, 1)

    def test_invalid_completion_keeps_both_misses(self):
        passed = [dict(row, result="passed") for row in TRANSCRIPT]
        for completed in (None, 1, True, "01", ["01", "1", None],
                          ["01", "1", []], [{"attempt": "01"}, "1"],
                          ["01", ["1"]], ["1", "1"], ["01", 1]):
            with self.subTest(completed=completed):
                self.assertEqual(compare(TRANSCRIPT, completed),
                                 ({self.first, self.second},
                                  {"omitted_failure_lower_bound": 2}))
                self.assertEqual(compare(passed, completed),
                                 (set(), {"omitted_failure_lower_bound": 0}))

    def test_reordered_completion_preserves_opaque_ids(self):
        self.assertEqual(compare(TRANSCRIPT, ["1", "01", "1"]),
                         ({self.first, self.second},
                          {"omitted_failure_lower_bound": 2,
                           "comparison_prs": 1, "affected_prs": 1}))

    def test_malformed_rows_preserve_only_independent_failures(self):
        malformed = [None, [], "failed", 1, {}, dict(ERROR, version="test-events.v2"),
                     dict(ERROR, run_attempt_id=[]), dict(ERROR, test_id={}),
                     dict(ERROR, test_attempt=1.0), dict(ERROR, result=["failed"])]
        for field in ERROR:
            missing = ERROR.copy()
            del missing[field]
            malformed.append(missing)
        for row in malformed:
            with self.subTest(row=row):
                self.assertEqual(compare([row, *TRANSCRIPT[2:]], EXPECTED),
                                 ({self.second}, {"omitted_failure_lower_bound": 1}))
                for rows in ([row, *TRANSCRIPT], [*TRANSCRIPT, row]):
                    self.assertEqual(compare(rows, EXPECTED),
                                     ({self.first, self.second},
                                      {"omitted_failure_lower_bound": 2}))

    def test_malformed_evidence_keeps_zero_lower_bound_incomplete(self):
        passed = [dict(row, result="passed") for row in TRANSCRIPT]
        self.assertEqual(compare(passed, EXPECTED),
                         (set(), {"omitted_failure_lower_bound": 0,
                                  "comparison_prs": 1, "affected_prs": 0}))
        self.assertEqual(compare([*passed, dict(ERROR, result={})], EXPECTED),
                         (set(), {"omitted_failure_lower_bound": 0}))

    def test_occurrences_after_each_delivery(self):
        both = {self.first, self.second}
        for n, wanted in enumerate([{self.first}] * 3 + [both] * 3, 1):
            with self.subTest(prefix=n):
                misses, report = compare(TRANSCRIPT[:n], ["01"])
                self.assertEqual(misses, wanted)
                self.assertEqual(report, {"omitted_failure_lower_bound": len(wanted)})

    def test_complete_and_redelivered(self):
        for rows in (TRANSCRIPT, TRANSCRIPT * 2, list(reversed(TRANSCRIPT))):
            misses, report = compare(rows, ["01", "1", "01"])
            self.assertEqual(misses, {self.first, self.second})
            self.assertEqual(report, {"omitted_failure_lower_bound": 2,
                                      "comparison_prs": 1, "affected_prs": 1})

    def test_incomplete_proof_retains_known_failures(self):
        for rows, completed in [
            (TRANSCRIPT[:-1], ["01", "1"]),
            (TRANSCRIPT, ["1"]),
        ]:
            self.assertEqual(compare(rows, completed)[1],
                             {"omitted_failure_lower_bound": 2})

    def test_contradictory_slot_is_unconfirmed_in_both_orders(self):
        # Supply complete inventory and completion markers in every case.
        # Only the other opaque CI attempt can independently confirm a miss.
        for other_result in ("passed", "failed"):
            other = dict(TRANSCRIPT[3], result=other_result)
            independent = {self.second} if other_result == "failed" else set()
            for pair in ((ERROR, dict(ERROR, result="passed")),
                         (dict(ERROR, result="passed"), ERROR)):
                with self.subTest(first=pair[0]["result"], other=other_result):
                    rows = [*pair, pair[0].copy(), TRANSCRIPT[2], other, *TRANSCRIPT[4:]]
                    self.assertEqual(compare(rows, EXPECTED),
                                     (independent, {"omitted_failure_lower_bound": len(independent)}))

    def test_unbound_or_noncanonical_row_cannot_supply_missing_failure(self):
        for change in (dict(run_attempt_id=1), dict(run_id="other"),
                       dict(result="errored"), dict(test_attempt=True)):
            rows = [dict(row, **change) if row == ERROR else row for row in TRANSCRIPT]
            self.assertEqual(compare(rows, EXPECTED),
                             ({self.second}, {"omitted_failure_lower_bound": 1}))


if __name__ == "__main__":
    unittest.main(verbosity=2)
