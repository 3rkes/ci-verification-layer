"""Local, opt-in observation of pytest's final phase reports."""
from contextlib import suppress
from contextvars import ContextVar
import hashlib
import json
import os
from pathlib import Path
import re
import sys
from tempfile import NamedTemporaryFile

import pytest


_reporter = pytest.StashKey()
_active_phases = ContextVar("ci_verification_phases", default=None)


def pytest_configure(config):
    with suppress(Exception):
        configure_reporter(config)


def configure_reporter(config):
    names = ("repo", "head_sha", "run_id", "attempt_id")
    identity = {name: os.environ.get("CIV_" + name.upper()) for name in names}
    directory = os.environ.get("CIV_EVENTS_DIR")
    if directory and all(identity.values()) and re.fullmatch(
        r"(?:[0-9a-fA-F]{40}|[0-9a-fA-F]{64})", identity["head_sha"]
    ):
        config.stash[_reporter] = Reporter(config, Path(directory), identity)


@pytest.hookimpl(hookwrapper=True, tryfirst=True)
def pytest_runtest_protocol(item, nextitem):
    reporter = item.config.stash.get(_reporter, None)
    if reporter is None:
        yield
        return
    phases = {}
    token = _active_phases.set(phases)
    collector = None
    if reporter.full:
        with suppress(Exception):
            collector = reporter.start_coverage()
    try:
        yield
    finally:
        _active_phases.reset(token)
        paths = None
        if collector is not None:
            with suppress(Exception):
                paths = reporter.coverage_paths(collector)
        if phases:
            with suppress(Exception):
                reporter.write(item.nodeid, phases, paths)


def pytest_runtest_logreport(report):
    phases = _active_phases.get()
    if phases is not None:
        with suppress(Exception):
            if report.when in ("setup", "call", "teardown"):
                phases[report.when] = report.outcome


class Reporter:
    def __init__(self, config, directory, identity):
        self.root = config.rootpath.resolve()
        self.directory = directory
        self.identity = identity
        self.full = os.environ.get("CIV_FULL_RUN") == "1"

    def start_coverage(self):
        from coverage import Coverage

        if Coverage.current() is not None or sys.gettrace() is not None:
            return None
        collector = Coverage(data_file=None, config_file=False)
        try:
            collector.start()
        except Exception:
            # start() may have installed tracing before raising.
            if Coverage.current() in (None, collector):
                with suppress(Exception):
                    collector.stop()
            raise
        return collector, sys.gettrace()

    def coverage_paths(self, measurement):
        from coverage import Coverage

        collector, own_trace = measurement
        if Coverage.current() is not collector:
            return None
        current_trace = sys.gettrace()
        try:
            try:
                collector.stop()
            except Exception:
                if Coverage.current() is collector:
                    with suppress(Exception):
                        collector.stop()
                raise
        finally:
            # A debugger may have installed a trace during the test.
            if current_trace is not own_trace and sys.gettrace() is None:
                sys.settrace(current_trace)
        if current_trace is not own_trace:
            return None
        data = collector.get_data()
        paths = set()
        for filename in data.measured_files():
            path = Path(filename).resolve()
            if path.is_relative_to(self.root) and data.lines(filename):
                paths.add(path.relative_to(self.root).as_posix())
        return sorted(paths)

    def write(self, nodeid, phases, coverage):
        identity = dict(self.identity, runner="pytest", test_id=nodeid)
        key = hashlib.sha256(json.dumps(identity, sort_keys=True).encode()).hexdigest()
        outcomes = phases.values()
        outcome = next((v for v in ("failed", "skipped") if v in outcomes),
                       phases.get("call", next(iter(outcomes))))
        event = dict(identity, outcome=outcome, phases=phases)
        if coverage is not None:
            event["coverage"] = coverage
        self.directory.mkdir(parents=True, exist_ok=True)
        with NamedTemporaryFile(dir=self.directory, delete=False) as tmp:
            try:
                tmp.write(json.dumps(event, sort_keys=True).encode())
                tmp.close()
                os.replace(tmp.name, self.directory / (key + ".json"))
            finally:
                Path(tmp.name).unlink(missing_ok=True)
