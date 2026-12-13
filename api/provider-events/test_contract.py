"""Offline executable examples for the verified provider-event handoff."""
import json
import re
import unittest

SCOPE = ("github", 11, 22)
PR = dict(version=1, provider="github", installation=11, repository=22,
          delivery="00000000-0000-0000-0000-000000000001", kind="pull_request",
          action="opened", revision="a" * 40, pr=7)
RUN = {k: v for k, v in PR.items() if k != "pr"}
RUN.update(delivery="00000000-0000-0000-0000-000000000002", kind="workflow_run",
           action="completed", run=9, attempt=1)
ACTIONS = {"pull_request": ("opened", "reopened", "synchronize"),
           "workflow_run": ("completed",)}


def unique(pairs):
    result = dict(pairs)
    if len(result) != len(pairs):
        raise ValueError("duplicate field")
    return result


def reject_constant(_):
    raise ValueError("invalid JSON constant")


def positive_id(value):
    return type(value) is int and 0 < value < 2**63


def receive(wire, verified_scope, seen):
    """Serial fixture model. Caller supplies scope from the verified boundary."""
    if len(wire) > 2048:
        return "invalid"
    try:
        row = json.loads(wire.decode("utf-8"), object_pairs_hook=unique,
                         parse_constant=reject_constant)
    except (ValueError, RecursionError):
        return "invalid"
    if not isinstance(row, dict) or type(row.get("version")) is not int:
        return "invalid"
    if row["version"] != 1:
        return "ignored"
    scope = tuple(row.get(k) for k in ("provider", "installation", "repository"))
    if (scope != verified_scope or scope[0] != "github"
            or not all(positive_id(v) for v in scope[1:])):
        return "invalid"
    kind, action = row.get("kind"), row.get("action")
    if not all(isinstance(v, str) and v for v in (kind, action)):
        return "invalid"
    if kind not in ACTIONS or action not in ACTIONS[kind]:
        return "ignored"
    if kind == "pull_request":
        ids, forbidden = ("pr",), ("run", "attempt")
    else:
        ids, forbidden = ("run", "attempt"), ("pr",)
    if any(k in row for k in forbidden) or not all(positive_id(row.get(k)) for k in ids):
        return "invalid"
    revision, delivery = row.get("revision"), row.get("delivery")
    if not isinstance(revision, str) or not re.fullmatch("[0-9a-f]{40}", revision):
        return "invalid"
    if not isinstance(delivery, str) or not re.fullmatch("[0-9a-f]{8}(?:-[0-9a-f]{4}){3}-[0-9a-f]{12}", delivery):
        return "invalid"
    key = (*scope, delivery)
    value = (1, kind, action, revision, *(row[k] for k in ids))
    if key in seen:
        return "duplicate" if seen[key] == value else "conflict"
    seen[key] = value
    return "accepted"


class Contract(unittest.TestCase):
    def setUp(self):
        self.seen = {}

    def send(self, row, scope=SCOPE):
        return receive(json.dumps(row).encode(), scope, self.seen)

    def test_allowed_actions_and_projection(self):
        for base in (PR, RUN):
            for action in ACTIONS[base["kind"]]:
                self.seen.clear()
                row = dict(base, action=action, future={"result": "passed"})
                self.assertEqual(self.send(row), "accepted")
                identity = (*SCOPE, base["delivery"])
                subject = (7,) if base == PR else (9, 1)
                self.assertEqual(self.seen, {identity: (1, base["kind"], action, "a"*40, *subject)})
                self.assertEqual(self.send(dict(base, action=action)), "duplicate")

    def test_conflicts_preserve_first_binding(self):
        self.send(RUN)
        before = self.seen.copy()
        for changes in (dict(run=10), dict(attempt=2), dict(revision="b"*40)):
            self.assertEqual(self.send(dict(RUN, **changes)), "conflict")
        self.assertEqual(self.send(dict(PR, delivery=RUN["delivery"])), "conflict")
        self.assertEqual(self.seen, before)
        self.assertEqual(self.send(dict(RUN, delivery=PR["delivery"], attempt=2)), "accepted")

    def test_scope_is_trusted_and_partitions_delivery(self):
        for key in ("installation", "repository"):
            row = dict(PR, **{key: 33})
            self.assertEqual(self.send(row), "invalid")
            self.assertEqual(self.send(row, ("github", row["installation"], row["repository"])), "accepted")
        self.assertEqual(self.send(PR, None), "invalid")
        self.assertEqual(self.send(PR), "accepted")

    def test_missing_malformed_and_cross_kind(self):
        for base in (PR, RUN):
            for field in base:
                with self.subTest(field=field):
                    self.assertEqual(self.send({k: v for k, v in base.items() if k != field}), "invalid")
        for changes in (dict(attempt=True), dict(run=0), dict(pr=1), dict(repository=-1),
                        dict(run=2**63), dict(revision="main"), dict(delivery=""),
                        dict(action=[]), dict(version=True), dict(provider="other")):
            self.assertEqual(self.send(dict(RUN, **changes)), "invalid")
        self.assertEqual(self.send(dict(PR, attempt=2)), "invalid")
        self.assertFalse(self.seen)

    def test_future_values_and_bad_wire(self):
        for changes in (dict(version=2), dict(kind="push"), dict(action="queued")):
            self.assertEqual(self.send(dict(RUN, **changes)), "ignored")
        wire = json.dumps(RUN).encode()
        for bad in (b"[]", b"{", b"\xff", b'{"attempt":2,' + wire[1:],
                    b'{"future":NaN,' + wire[1:], wire.ljust(2049)):
            self.assertEqual(receive(bad, SCOPE, self.seen), "invalid")
        self.assertFalse(self.seen)
        self.assertEqual(receive(wire.ljust(2048), SCOPE, self.seen), "accepted")


if __name__ == "__main__":
    unittest.main()
