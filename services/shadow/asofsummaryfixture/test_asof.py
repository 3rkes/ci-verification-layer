"""Offline #264 contract. Stored-event acceptance (#25) and real replay (#44) remain gated."""

import json
import unittest
from dataclasses import dataclass, replace
from datetime import datetime, timedelta, timezone


START = datetime(2026, 1, 1, tzinfo=timezone.utc)
END = START + timedelta(hours=336)
A, B, C = (END + timedelta(hours=i) for i in range(3))
HEAD = "a" * 40


@dataclass(frozen=True)
class Run:
    head: str = HEAD
    run_id: str = "full-suite"
    attempt: int = 1


@dataclass(frozen=True)
class Outcome:
    observed: datetime
    run: Run
    test: str
    execution: int
    result: str


@dataclass(frozen=True)
class TerminalProof:
    observed: datetime
    run: Run
    independent: bool = True


@dataclass(frozen=True)
class Annotation:
    observed: datetime
    run: Run
    test: str
    execution: int
    classification: str


RUN = Run()
OMITTED = frozenset({"case-a"})
FAIL = Outcome(A, RUN, "case-a", 1, "failed")
PASS = Outcome(B, RUN, "case-a", 2, "passed")
PROOF = TerminalProof(B, RUN)
REVISION = Annotation(C, RUN, "case-a", 1, "flaky")


def snapshot(events, cutoff, decided=START):
    """Render the one synthetic decision from records visible by cutoff."""
    rows = []
    if START <= decided < END and decided <= cutoff:
        visible = [e for e in events if e.observed <= cutoff and e.run == RUN]
        misses = sorted({(e.test, e.execution) for e in visible
                         if isinstance(e, Outcome) and e.test in OMITTED
                         and e.result == "failed"})
        complete = any(isinstance(e, TerminalProof) and e.independent for e in visible)
        details = []
        for test, execution in misses:
            revisions = [e for e in visible if isinstance(e, Annotation)
                         and (e.test, e.execution) == (test, execution)]
            latest = max(revisions, key=lambda e: e.observed, default=None)
            details.append([test, execution, latest.classification if latest else "unknown"])
        rows.append(dict(bound="exact" if complete else "lower", count=len(misses),
                         misses=details))
    return json.dumps(rows, sort_keys=True, separators=(",", ":")).encode("ascii")


class AsOfContract(unittest.TestCase):
    lower = b'[{"bound":"lower","count":1,"misses":[["case-a",1,"unknown"]]}]'
    exact = b'[{"bound":"exact","count":1,"misses":[["case-a",1,"unknown"]]}]'
    revised = b'[{"bound":"exact","count":1,"misses":[["case-a",1,"flaky"]]}]'

    def test_historical_reads_after_each_arrival(self):
        records = [FAIL]
        at_a = snapshot(records, A)
        self.assertEqual(at_a, self.lower)
        records.extend([PASS, PROOF])
        at_b = snapshot(records, B)
        self.assertEqual(at_b, self.exact)
        self.assertEqual(snapshot(records, A), at_a)
        records.append(REVISION)
        self.assertEqual(snapshot(records, C), self.revised)
        self.assertEqual(snapshot(records, B), at_b)
        self.assertEqual(snapshot(records, A), at_a)

    def test_only_exact_independent_proof_finalizes(self):
        for proof in (None, replace(PROOF, run=Run(head="b" * 40)),
                      replace(PROOF, run=Run(attempt=2)), replace(PROOF, independent=False),
                      replace(PROOF, run=Run(run_id="another-suite"))):
            with self.subTest(proof=proof):
                records = [FAIL, PASS] if proof is None else [FAIL, PASS, proof]
                self.assertEqual(snapshot(records, B), self.lower)

    def test_only_bound_revision_labels_the_failure(self):
        for revision in (replace(REVISION, run=Run(attempt=2)),
                         replace(REVISION, run=Run(head="b" * 40)),
                         replace(REVISION, execution=2), replace(REVISION, test="case-b")):
            with self.subTest(revision=revision):
                self.assertEqual(snapshot([FAIL, PASS, PROOF, revision], C), self.exact)
        self.assertEqual(snapshot([PROOF, REVISION], C),
                         b'[{"bound":"exact","count":0,"misses":[]}]')

    def test_half_open_decision_window(self):
        tick = timedelta(microseconds=1)
        for decided, expected in ((START - tick, b"[]"), (START, self.lower),
                                  (END - tick, self.lower), (END, b"[]")):
            with self.subTest(decided=decided):
                self.assertEqual(snapshot([FAIL], A, decided), expected)
