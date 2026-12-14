"""Serialized local writes of schema-validated v1 messages to one Compose service."""
import argparse
import json
import subprocess
import sys
from decimal import Decimal
from pathlib import Path

COMPOSE = Path(__file__).resolve().parents[2] / "infra" / "compose.yaml"
FIELDS = ("repo", "head_sha", "runner", "run_id", "run_attempt_id", "test_id", "test_attempt")
EVENT_KEY = "(" + ", ".join(FIELDS) + ")"


def canonical(value):
    """Order object keys without rounding a contract number through binary float."""
    if isinstance(value, dict):
        return "{" + ",".join(json.dumps(k) + ":" + canonical(value[k]) for k in sorted(value)) + "}"
    if isinstance(value, list):
        return "[" + ",".join(map(canonical, value)) + "]"
    if isinstance(value, Decimal):
        number = format(value, "f")
        return number.rstrip("0").rstrip(".") if "." in number else number
    return json.dumps(value, ensure_ascii=False, allow_nan=False)


def literal(value):
    # Only hexadecimal digits derived from UTF-8 enter the SQL text.
    return "unhex('" + value.encode().hex() + "')"


def check(condition, error):
    return f"SELECT throwIf({condition}, '{error}');"


def insert_once(table, predicate, payload):
    rows = f"FROM {table} WHERE {predicate}"
    return (check(f"(SELECT countIf(payload != {payload}) {rows}) > 0", "conflicting delivery")
            + f" INSERT INTO {table} (payload) SELECT {payload} WHERE (SELECT count() {rows}) = 0;")


def write_sql(message, expected_revision=None):
    version = message["version"]
    payload = literal(canonical(message))
    if expected_revision is not None and version != "miss.v1":
        raise ValueError("only miss annotations have revisions")
    if version == "selection.v1" and message.get("kind") == "response":
        decision = literal(message["decision_id"])
        return insert_once("decisions_v1", f"decision_id = {decision}", payload)
    if version not in ("test-events.v1", "miss.v1"):
        raise ValueError("unsupported message")
    key = "(" + ", ".join(literal(canonical(message[k]) if k == "test_attempt" else message[k]) for k in FIELDS) + ")"
    if version == "test-events.v1":
        return insert_once("test_events_v1", f"{EVENT_KEY} = {key}", payload)

    decision = literal(message["decision_id"])
    observation = literal(canonical({k: v for k, v in message.items()
                                     if k not in ("flaky_classification", "attribution")}))
    attribution = literal(canonical(message["attribution"]))
    classification = literal(message["flaky_classification"])
    predicate = f"decision_id = {decision} AND event_key = {key}"
    current = f"FROM misses_v1 WHERE {predicate}"
    event_match = (f"{EVENT_KEY} = {key} AND JSONExtractString(payload, 'result') IN ('failed', 'error') "
                   f"AND JSONExtractString(payload, 'observed_at') = {literal(message['observed_at'])}")
    binding = " AND ".join(f"JSONExtractString(payload, '{k}') = {literal(message[k])}"
                           for k in ("repo", "head_sha", "runner"))
    checks = [
        check(f"(SELECT count() FROM test_events_v1 WHERE {event_match}) != 1", "missing omitted failure"),
        check(f"(SELECT count() FROM decisions_v1 WHERE decision_id = {decision} AND {binding}) != 1",
              "decision binding mismatch"),
        check(f"(SELECT count() FROM skipped_tests_v1 WHERE decision_id = {decision} "
              f"AND test_id = {literal(message['test_id'])}) != 1", "missing skip reason"),
        check(f"(SELECT countIf(observation_json != {observation}) {current}) > 0", "conflicting miss"),
    ]
    revision = 1
    condition = f"(SELECT count() {current}) = 0"
    if expected_revision is None:
        # Replays must match a previously committed payload. Fresh annotations need CAS.
        checks.append(check(f"(SELECT count() {current}) > 0 AND (SELECT count() FROM miss_history_v1 "
                            f"WHERE {predicate} AND attribution = {attribution} "
                            f"AND flaky_classification = {classification}) = 0", "annotation revision required"))
    else:
        if type(expected_revision) is not int or expected_revision < 1:
            raise ValueError("expected revision must be a positive integer")
        revision = expected_revision + 1
        replay = (f"(SELECT count() FROM miss_history_v1 WHERE {predicate} AND revision = {revision} "
                  f"AND attribution = {attribution} AND flaky_classification = {classification}) > 0")
        condition = f"(SELECT count() {current} AND current_revision = {expected_revision}) = 1"
        checks.append(check(f"NOT ({condition} OR {replay})", "stale annotation revision"))
        checks.append(check(f"{condition} AND (SELECT count() {current} AND "
                            f"JSONExtractString(attribution_json, 'status') = 'attributed' "
                            f"AND attribution_json != {attribution}) > 0", "conflicting attribution"))
    checks.append(f"INSERT INTO miss_history_v1 SELECT {decision}, {key}, {revision}, {observation}, "
                  f"{attribution}, {classification} WHERE {condition};")
    return "\n".join(checks)


def store(project, message, revision=None):
    command = ["docker", "compose", "-p", project, "-f", str(COMPOSE), "exec", "-T", "clickhouse",
               "flock", "/var/lib/clickhouse/verification-writer.lock", "clickhouse-client",
               "--database", "verification_events", "--multiquery"]
    subprocess.run(command, input=write_sql(message, revision), text=True, check=True,
                   stdout=subprocess.DEVNULL)


if __name__ == "__main__":
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("project", help="local Compose project name")
    parser.add_argument("--expected-revision", type=int)
    args = parser.parse_args()
    store(args.project, json.load(sys.stdin, parse_float=Decimal), args.expected_revision)
