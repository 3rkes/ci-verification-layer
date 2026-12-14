// Offline replay from the repository root:
// npm_config_offline=true bash .github/scripts/run-area-tests.sh replay
import assert from 'node:assert/strict';
import { createHash } from 'node:crypto';
import { readFileSync } from 'node:fs';
import test from 'node:test';

const bytes = readFileSync(new URL('../../api/history/transcript.json', import.meta.url));
const source = JSON.parse(bytes);
const start = '2026-11-01T00:00:00Z';
const end = '2026-12-01T00:00:00Z';
const roster = {
  'r/w/old/first/build': 61,
  'r/w/old/second/build': 2,
  'r/w/old/first/missing': null,
  'r/w/old/first/reversed': null,
};

test('pinned 30-day transcript establishes four scoped executions and 63 observed seconds', () => {
  const hash = createHash('sha1').update('blob ' + bytes.length + '\0').update(bytes).digest('hex');
  assert.equal(hash, 'afed28c20367ec4b3e35a30bf7068bef6f284b97');
  assert.deepEqual(source.request, {version: 1, repo_id: 'r', from_utc: start, to_utc: end, cursor: null});
  assert.equal(Date.parse(end) - Date.parse(start), 30 * 86400000);
  const jobs = new Map();
  for (const {result} of source.calls) {
    for (const job of result.records) {
      assert.ok(start <= job.started_at && job.started_at < end);
      const key = [job.repo_id, job.workflow_id, job.run_id, job.run_attempt_id, job.job_id].join('/');
      if (jobs.has(key)) assert.deepEqual(jobs.get(key), job);
      jobs.set(key, job);
    }
  }
  const durations = {};
  for (const [key, job] of jobs) {
    const seconds = (Date.parse(job.ended_at) - Date.parse(job.started_at)) / 1000;
    durations[key] = seconds >= 0 ? seconds : null;
  }
  assert.deepEqual(durations, roster);
  const timed = Object.values(durations).filter(value => value !== null);
  assert.equal(timed.length, 2);
  assert.equal(timed.reduce((a, b) => a + b, 0), 63);
  assert.equal(durations['r/w/old/second/build'], 2);
});

// Normalized review examples. The page cursor ending cannot prove window retention.
const summary = {
  repo: 'r', from_inclusive: start, to_exclusive: end, days: 30,
  traversal: 'partial', observed_jobs: 4, timed: '2/4', priced: '0/4',
  observed_seconds: 63, retry_seconds: 2, full_jobs: null, full_seconds: null,
  actual_billing: null,
};
const report = `Repository r | [2026-11-01T00:00:00Z, 2026-12-01T00:00:00Z) | 30 days
Traversal: partial
Observed jobs: 4
Timed: 2/4
Priced: 0/4
Observed seconds: 63
Observed retry seconds: 2
Full-window jobs: unknown
Full-window seconds: unknown
Actual billing: unknown`;

// Each presentation is judged against its own hand-authored example.
function verdict(text, json, expectedText = report, expectedJSON = summary) {
  const checks = [
    () => assert.equal(text, expectedText),
    () => assert.deepEqual(JSON.parse(json), expectedJSON),
  ];
  return checks.map(check => {
    try { check(); return true; }
    catch (error) {
      if (error instanceof assert.AssertionError || error instanceof SyntaxError) return false;
      throw error;
    }
  });
}

const goodJSON = JSON.stringify(summary);
test('partial artifacts accept 2/4 timed, 0/4 priced and unknown window totals and billing', () => {
  assert.deepEqual(verdict(report, goodJSON), [true, true]);
});

const negatives = [
  ['dropped unknown-duration job',
    report.replace('jobs: 4', 'jobs: 3').replaceAll('/4', '/3'),
    {...summary, observed_jobs: 3, timed: '2/3', priced: '0/3'}],
  ['relabeled complete traversal', report.replace('partial', 'complete'),
    {...summary, traversal: 'complete'}],
];
for (const [name, badText, badJSON] of negatives) {
  test(name + ' in text alone fails at 63 seconds', () => {
    assert.deepEqual(verdict(badText, goodJSON), [false, true]);
  });
  test(name + ' in JSON alone fails at 63 seconds', () => {
    assert.deepEqual(verdict(report, JSON.stringify(badJSON)), [true, false]);
  });
}

// Separate synthetic capture controls for the same requested scope.
const emptyScope = {repo: 'r', from: start, to: end};
const verifiedEmpty = {capture: 'synthetic-empty', scope: emptyScope, jobs: [],
  retention: {capture: 'synthetic-empty', scope: emptyScope, coversWindow: true},
  traversal: {capture: 'synthetic-empty', scope: emptyScope, exhausted: true}};
const partialEmpty = {capture: 'synthetic-partial', scope: emptyScope, jobs: []};

function emptyExpectations(capture) {
  assert.deepEqual(capture.scope, emptyScope);
  assert.deepEqual(capture.jobs, []);
  const bound = proof => proof?.capture === capture.capture &&
    proof.scope.repo === capture.scope.repo && proof.scope.from === start && proof.scope.to === end;
  const complete = bound(capture.retention) && capture.retention.coversWindow &&
    bound(capture.traversal) && capture.traversal.exhausted;
  const state = complete ? 'complete' : 'partial';
  const total = complete ? '0' : 'unknown';
  return [`Repository r | [2026-11-01T00:00:00Z, 2026-12-01T00:00:00Z) | 30 days
Traversal: ${state}
Observed jobs: 0
Timed: 0/0
Priced: 0/0
Observed seconds: ${total}
Observed retry seconds: ${total}
Full-window jobs: ${total}
Full-window seconds: ${total}
Actual billing: unknown`, {...summary, traversal: state, observed_jobs: 0,
    timed: '0/0', priced: '0/0', observed_seconds: complete ? 0 : null, retry_seconds: complete ? 0 : null,
    full_jobs: complete ? 0 : null, full_seconds: complete ? 0 : null}];
}
test('verified empty permits zero full-window jobs and seconds only with bound evidence', () => {
  const [text, json] = emptyExpectations(verifiedEmpty);
  assert.match(text, /Observed seconds: 0\nObserved retry seconds: 0/);
  assert.deepEqual([json.observed_seconds, json.retry_seconds], [0, 0]);
  assert.match(text, /Full-window jobs: 0\nFull-window seconds: 0/);
  assert.deepEqual([json.full_jobs, json.full_seconds, json.actual_billing], [0, 0, null]);
  const partial = emptyExpectations(partialEmpty);
  assert.deepEqual(verdict(text, JSON.stringify(json), ...partial), [false, false]);
  assert.deepEqual(emptyExpectations({...partialEmpty, retention: verifiedEmpty.retention,
    traversal: verifiedEmpty.traversal}), partial);
});
test('unproven partial empty keeps full-window jobs and seconds unknown in both formats', () => {
  const [text, json] = emptyExpectations(partialEmpty);
  assert.match(text, /Full-window jobs: unknown\nFull-window seconds: unknown/);
  assert.deepEqual([json.full_jobs, json.full_seconds, json.actual_billing], [null, null, null]);
  assert.deepEqual(verdict(text.replace('Full-window seconds: unknown', 'Full-window seconds: 0'),
    JSON.stringify({...json, full_seconds: 0}), text, json), [false, false]);
});

for (const [label, field] of [
  ['Observed seconds', 'observed_seconds'],
  ['Observed retry seconds', 'retry_seconds'],
]) {
  test('unproven partial empty rejects numeric zero for ' + field + ' in either format', () => {
    const [text, json] = emptyExpectations(partialEmpty);
    assert.ok(text.split('\n').includes('Observed jobs: 0'));
    assert.equal(json.observed_jobs, 0);
    const unknown = label + ': unknown';
    assert.ok(text.split('\n').includes(unknown));
    assert.equal(json[field], null);
    assert.deepEqual(verdict(text.replace(unknown, label + ': 0'), JSON.stringify(json),
      text, json), [false, true]);
    assert.deepEqual(verdict(text, JSON.stringify({...json, [field]: 0}),
      text, json), [true, false]);
  });
}
