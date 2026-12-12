"""Local, opt-in observation of pytest's final phase reports."""
from contextlib import suppress
from datetime import datetime, timezone
import hashlib
import json
import os
from pathlib import Path
import re
import sys
from tempfile import NamedTemporaryFile

import pytest


_reporter = pytest.StashKey()
_executions = pytest.StashKey()


def pytest_configure(config):
    with suppress(Exception):
        configure_reporter(config)


def configure_reporter(config):
    identity = {name: os.environ.get("CIV_" + name.upper(), "")
                for name in ("repo", "head_sha", "run_id")}
    identity["run_attempt_id"] = os.environ.get("CIV_ATTEMPT_ID", "")
    directory = os.environ.get("CIV_EVENTS_DIR")
    if directory and all(valid_id(value) for value in identity.values()) and re.fullmatch(
        r"(?:[0-9a-fA-F]{40}|[0-9a-fA-F]{64})", identity["head_sha"]
    ):
        identity["head_sha"] = identity["head_sha"].lower()
        config.stash[_reporter] = Reporter(config, Path(directory), identity)


def valid_id(value):
    return bool(value.strip() and len(value) <= 1024 and not re.search(r"[\x00-\x1f\x7f]", value))


@pytest.hookimpl(hookwrapper=True, tryfirst=True)
def pytest_runtest_protocol(item, nextitem):
    reporter = item.config.stash.get(_reporter, None)
    if reporter is None or not valid_id(item.nodeid):
        yield
        return
    executions = []
    item.stash[_executions] = executions
    collector = None
    if reporter.full:
        with suppress(Exception):
            collector = reporter.start_coverage()
    try:
        yield
    finally:
        del item.stash[_executions]
        paths = None
        if collector is not None:
            with suppress(Exception):
                paths = reporter.coverage_paths(collector)
        for occurrence, phases in enumerate(executions, start=1):
            with suppress(Exception):
                reporter.write(item.nodeid, phases, paths if len(executions) == 1 else None,
                               occurrence)


@pytest.hookimpl(wrapper=True, tryfirst=True)
def pytest_runtest_makereport(item, call):
    report = yield
    # Observe the completed phase before retry plugins rewrite it for logging.
    with suppress(Exception):
        executions = item.stash.get(_executions, None)
        if executions is not None:
            if report.when == "setup" or not executions:
                executions.append({})
            executions[-1][report.when] = (report.outcome, report.duration, report.stop)
    return report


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
                relative = path.relative_to(self.root).as_posix()
                if (len(relative) > 1024 or re.search(r"[\\\x00-\x1f\x7f]", relative)
                        or re.match(r"[A-Za-z]:", relative)):
                    return None
                paths.add(relative)
        return sorted(paths)

    def write(self, nodeid, phases, coverage, occurrence):
        outcomes = {phase: report[0] for phase, report in phases.items()}
        if any(outcomes.get(phase) == "failed" for phase in ("setup", "teardown")):
            result = "error"
        elif "failed" in outcomes.values():
            result = "failed"
        elif "skipped" in outcomes.values():
            result = "skipped"
        elif outcomes.get("call") == "passed":
            result = "passed"
        else:
            return
        stopped = next(reversed(phases.values()))[2]
        observed = datetime.fromtimestamp(stopped, timezone.utc)
        event = dict(self.identity, version="test-events.v1", runner="pytest",
                     test_id=nodeid, test_attempt=occurrence, result=result,
                     observed_at=observed.isoformat().replace("+00:00", "Z"),
                     duration_ms=round(1000 * sum(report[1] for report in phases.values())))
        if coverage is not None:
            event["coverage"] = coverage
        payload = json.dumps(event, sort_keys=True).encode()
        key = hashlib.sha256(payload).hexdigest()
        self.directory.mkdir(parents=True, exist_ok=True)
        with NamedTemporaryFile(dir=self.directory, delete=False) as tmp:
            try:
                tmp.write(payload)
                tmp.close()
                os.replace(tmp.name, self.directory / (key + ".json"))
            finally:
                Path(tmp.name).unlink(missing_ok=True)
