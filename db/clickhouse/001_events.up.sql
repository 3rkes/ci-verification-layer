CREATE DATABASE IF NOT EXISTS verification_events;

-- Keep the validated JSON for exact reconstruction, including absent coverage,
-- fractional UTC timestamps and unbounded contract integer fields.
CREATE TABLE IF NOT EXISTS verification_events.test_events_v1 (
    payload String,
    repo String MATERIALIZED JSONExtractString(payload, 'repo'),
    head_sha String MATERIALIZED JSONExtractString(payload, 'head_sha'),
    runner String MATERIALIZED JSONExtractString(payload, 'runner'),
    run_id String MATERIALIZED JSONExtractString(payload, 'run_id'),
    run_attempt_id String MATERIALIZED JSONExtractString(payload, 'run_attempt_id'),
    test_id String MATERIALIZED JSONExtractString(payload, 'test_id'),
    test_attempt String MATERIALIZED JSONExtractRaw(payload, 'test_attempt')
) ENGINE = MergeTree ORDER BY (repo, head_sha, runner, run_id, run_attempt_id, test_id, test_attempt);

CREATE TABLE IF NOT EXISTS verification_events.decisions_v1 (
    payload String,
    decision_id String MATERIALIZED JSONExtractString(payload, 'decision_id')
) ENGINE = MergeTree ORDER BY decision_id;

CREATE VIEW IF NOT EXISTS verification_events.skipped_tests_v1 AS
SELECT decision_id, JSONExtractString(skipped, 'test_id') AS test_id,
       JSONExtractRaw(skipped, 'reason') AS reason
FROM verification_events.decisions_v1
ARRAY JOIN JSONExtractArrayRaw(payload, 'skipped') AS skipped;

-- The observation and its annotations commit together. Each correction retains history.
CREATE TABLE IF NOT EXISTS verification_events.miss_history_v1 (
    decision_id String,
    event_key Tuple(String, String, String, String, String, String, String),
    revision UInt64,
    observation String,
    attribution String,
    flaky_classification Enum8('unknown' = 0, 'flaky' = 1, 'non_flaky' = 2)
) ENGINE = MergeTree ORDER BY (decision_id, event_key, revision);

CREATE VIEW IF NOT EXISTS verification_events.misses_v1 AS
SELECT decision_id, event_key, max(revision) AS current_revision,
       argMax(observation, revision) AS observation_json,
       argMax(attribution, revision) AS attribution_json,
       argMax(flaky_classification, revision) AS classification
FROM verification_events.miss_history_v1 GROUP BY decision_id, event_key;
