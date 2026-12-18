"""Job-local shadow observation for single-process pytest."""

from contextlib import suppress
from dataclasses import dataclass
from pathlib import Path
import re

import pytest

import ci_verification_pytest as native


@dataclass(frozen=True)
class Scope:
    repo: str
    base_sha: str
    head_sha: str
    runner: str
    inventory_id: str
    decision_id: str
    pr: int
    run_id: str
    run_attempt_id: str


@dataclass(frozen=True)
class Assignment:
    scope: Scope
    selected: frozenset
    skipped: frozenset


@dataclass(frozen=True)
class Inventory:
    repo: str
    head_sha: str
    runner: str
    inventory_id: str
    entries: tuple  # Independently registered (private nodeid, alias) pairs.


@dataclass(frozen=True)
class Ledger:
    assignment: Assignment
    terminal: bool
    attempts: frozenset  # Independently completed (alias, native ordinal) pairs.


class Receipt:
    def __init__(self, assignment):
        self.assignment = assignment
        self.failures = {}
        self.written = set()
        self.incomplete = False
        self.finished = False

    def complete(self, ledger):
        if (not self.finished or self.incomplete
                or not isinstance(ledger, Ledger)
                or ledger.terminal is not True
                or ledger.assignment != self.assignment
                or type(ledger.attempts) is not frozenset):
            return False
        # Compare before unpacking. Only validated native keys enter written.
        if not self.written or ledger.attempts != self.written:
            return False
        for key in ledger.attempts:
            if (type(key) is not tuple or len(key) != 2
                    or type(key[0]) is not str or type(key[1]) is not int):
                return False
        aliases = self.assignment.selected | self.assignment.skipped
        return (
            {alias for alias, _ in self.written} == aliases
            and all(n == 1 or (alias, n - 1) in self.written
                    for alias, n in self.written)
        )


class Observer:
    def __init__(self, assignment, inventory, checkout, lookup, directory):
        self.assignment = assignment
        self.inventory = inventory
        self.checkout = checkout
        self.lookup = lookup
        self.directory = directory
        self.receipt = Receipt(assignment)
        self.items = {}
        self.started = set()
        self.active = {}
        self.reporter = None
        self.measuring = {}

    def scope_matches(self, root):
        a = self.assignment
        s = a.scope
        return (
            s.runner == "pytest"
            and type(s.pr) is int and s.pr > 0
            and all(type(x) is str and native.valid_id(x) for x in
                    (s.repo, s.inventory_id, s.decision_id, s.run_id,
                     s.run_attempt_id))
            and all(type(x) is str
                    and re.fullmatch(r"(?:[0-9a-f]{40}|[0-9a-f]{64})", x)
                    for x in (s.base_sha, s.head_sha))
            and self.checkout(root) == (s.repo, s.head_sha)
            and self.lookup(s.repo, s.run_id, s.run_attempt_id) == a
        )

    @pytest.hookimpl(trylast=True)
    def pytest_collection_finish(self, session):
        try:
            self.bind(session)
        except Exception:
            self.receipt.incomplete = True

    def bind(self, session):
        config = session.config
        pm = config.pluginmanager
        if (not pm.is_blocked("ci_verification") or pm.is_registered(native)
                or session.testsfailed or not self.scope_matches(config.rootpath)):
            return

        a = self.assignment
        s = a.scope
        inv = self.inventory
        if ((inv.repo, inv.head_sha, inv.runner, inv.inventory_id)
                != (s.repo, s.head_sha, s.runner, s.inventory_id)):
            return
        catalog = dict(inv.entries)
        aliases = set(catalog.values())
        if (not catalog or len(inv.entries) != len(catalog)
                or len(aliases) != len(catalog)
                or any(type(x) is not str or not x or x.startswith("-")
                       or re.search(r"[\x00-\x1f\x7f]", x) for x in catalog)
                or any(type(x) is not str
                       or not re.fullmatch(r"civ_[0-9a-f]{32}", x, re.ASCII)
                       for x in aliases)
                or len(session.items) != len(catalog)
                or {item.nodeid for item in session.items} != catalog.keys()
                or type(a.selected) is not frozenset
                or type(a.skipped) is not frozenset
                or not a.selected or a.selected & a.skipped
                or a.selected | a.skipped != aliases):
            return

        identity = dict(repo=s.repo, head_sha=s.head_sha, run_id=s.run_id,
                        run_attempt_id=s.run_attempt_id)
        items = {item: (item.nodeid, catalog[item.nodeid])
                 for item in session.items}
        reporter = native.Reporter(config, Path(self.directory), identity, catalog)
        self.items = items
        self.reporter = reporter

    @pytest.hookimpl(wrapper=True, tryfirst=True)
    def pytest_runtest_protocol(self, item, nextitem):
        measurement = None
        if self.reporter is not None and self.reporter.full and item in self.items:
            with suppress(Exception):
                measurement = self.reporter.start_coverage()
        if measurement is None:
            return (yield)

        completed = []
        self.measuring[item] = completed
        paths = None
        normal_return = False
        try:
            result = yield
            normal_return = True
            return result
        finally:
            del self.measuring[item]
            with suppress(Exception):
                paths = self.reporter.coverage_paths(measurement)
            if (not normal_return or self.receipt.incomplete or item in self.active
                    or len(completed) != 1 or completed[0][0][1] != 1):
                paths = None
            for key, phases in completed:
                self.write(key, phases, paths)

    def write(self, key, phases, paths):
        try:
            self.reporter.write(key[0], phases, paths, key[1])
            self.receipt.written.add(key)
        except Exception:
            self.receipt.incomplete = True

    @pytest.hookimpl(wrapper=True, tryfirst=True)
    def pytest_runtest_makereport(self, item, call):
        report = yield
        if self.reporter is not None:
            try:
                self.phase(item, report)
            except Exception:
                self.active.pop(item, None)
                self.receipt.incomplete = True
        return report

    def phase(self, item, report):
        selector, alias = self.items[item]
        if (item.nodeid != selector or report.nodeid != selector
                or not self.scope_matches(item.config.rootpath)):
            self.receipt.incomplete = True
            self.active.pop(item, None)
            return

        # The supported retry plugin sets execution_count before setup.
        # Repeated setup without a distinct ordinal cannot establish identity.
        n = getattr(item, "execution_count", 1)
        if type(n) is not int or n < 1:
            self.receipt.incomplete = True
            self.active.pop(item, None)
            return
        key = alias, n
        if report.when == "setup":
            if item in self.active:
                self.receipt.incomplete = True
                del self.active[item]
            if key in self.started:
                self.receipt.incomplete = True
                return
            self.started.add(key)
            self.active[item] = key, {}

        execution = self.active.get(item)
        if execution is None or execution[0] != key:
            self.receipt.incomplete = True
            return
        phases = execution[1]
        when = report.when
        if (when not in {"setup", "call", "teardown"} or when in phases
                or report.outcome not in {"passed", "failed", "skipped"}):
            self.receipt.incomplete = True
            del self.active[item]
            return

        # Preserve the first confirmed failing phase before timing conversion,
        # teardown, serialization, or any subsequent retry can fail.
        if alias in self.assignment.skipped and report.failed:
            self.receipt.failures.setdefault(key, (when, report.outcome))
        phases[when] = report.outcome, report.duration, report.stop
        if when != "teardown":
            return
        del self.active[item]
        if phases["setup"][0] == "passed" and "call" not in phases:
            self.receipt.incomplete = True
            return
        completed = self.measuring.get(item)
        if completed is None:
            self.write(key, phases, None)
        else:
            completed.append((key, phases))

    def pytest_sessionfinish(self, session, exitstatus):
        if (self.reporter is None or self.active or exitstatus not in (0, 1)
                or self.started != self.receipt.written):
            self.receipt.incomplete = True
        self.receipt.finished = True


def run(args, assignment, inventory, checkout, lookup, directory):
    """Run caller-supplied native pytest arguments with shadow observation."""
    observer = Observer(assignment, inventory, checkout, lookup, directory)
    # Block the distribution entry point and its import-name alternative.
    # Importing Reporter above does not register the legacy configure hook.
    status = pytest.main(
        ["-p", "no:ci_verification", "-p", "no:ci_verification_pytest", *args],
        plugins=[observer],
    )
    if status not in (0, 1):
        observer.receipt.incomplete = True
    return status, observer.receipt
