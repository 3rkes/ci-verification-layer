import test from 'node:test';
import assert from 'node:assert/strict';
import { audit, fixture } from './audit.js';

test('30-day synthetic hand tally, including the complete crossing retry', () => {
  const report = audit(fixture('transcript'));
  assert.deepEqual(report, {
    evidence: 'synthetic', recorded_history: 'unavailable',
    from_utc: '2026-11-01T00:00:00Z', to_utc: '2026-12-01T00:00:00Z',
    attempts: [
      { run_id: 'old', run_attempt_id: 'first', jobs: [
        { job_id: 'build', seconds: 61 }, { job_id: 'missing', seconds: null },
        { job_id: 'reversed', seconds: null },
      ] },
      { run_id: 'old', run_attempt_id: 'second', jobs: [{ job_id: 'build', seconds: 2 }] },
    ],
    known_attempts: 2, attempt_count: 2, measured_jobs: 2, unknown_duration_jobs: 2,
    measured_job_seconds: 63, total_job_seconds: null,
    measured_retry_seconds: 2, total_retry_seconds: 2,
    actual_billing: null, realized_savings: null, selector_savings: null,
  });
});

test('exclude jobs starting before the window or exactly at its end', () => {
  const sample = fixture('transcript');
  const page = sample.calls.at(-1).result.records;
  for (const start of ['2026-10-31T23:59:59Z', sample.request.to_utc]) {
    page.push({ ...page[0], job_id: start, started_at: start, ended_at: start });
  }
  assert.deepEqual(audit(sample), audit(fixture('transcript')));
});

test('created-window listing omits a retry and cannot establish zero', () => {
  const gap = fixture('created-window-gap');
  const { request } = fixture('transcript');
  assert.ok(gap.synthetic_parent.created_at < request.from_utc);
  assert.ok(request.from_utc <= gap.synthetic_parent.job_started_at &&
    gap.synthetic_parent.job_started_at < request.to_utc);
  const sample = { request, calls: [{ input_cursor: null, result: gap.expected }] };
  const partial = audit(sample);
  assert.equal(partial.known_attempts, 0);
  for (const field of ['attempt_count', 'measured_job_seconds', 'total_job_seconds',
    'measured_retry_seconds', 'total_retry_seconds']) assert.equal(partial[field], null);
  sample.calls[0].result = { records: [], state: 'complete', cursor: null };
  assert.equal(audit(sample).total_job_seconds, 0);
});

test('interrupted pagination preserves known duration and leaves totals unknown', () => {
  const sample = fixture('transcript');
  sample.calls = sample.calls.slice(0, 2);
  const report = audit(sample);
  assert.equal(report.measured_job_seconds, 61);
  assert.equal(report.total_job_seconds, null);
  assert.equal(report.total_retry_seconds, null);
});
