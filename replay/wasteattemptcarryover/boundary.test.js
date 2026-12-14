import assert from 'node:assert/strict';
import test from 'node:test';

// UTC half-open interval [June 1, July 1). All identities and times are synthetic.
const start = Date.parse('2026-06-01T00:00:00Z');
const end = Date.parse('2026-07-01T00:00:00Z');
const original = { run: 'synthetic-A', attempt: 1, started: '2026-05-31T23:55:00Z' };
const retry = { run: 'synthetic-A', attempt: 2, started: '2026-06-30T23:59:40Z' };
const attempts = [original, retry];
const originalTime = { ...original, finished: '2026-05-31T23:56:30Z' };
const retryTime = { ...retry, finished: '2026-07-01T00:01:10Z' };

// Audit a proposed per-attempt breakdown as well as its headline total.
function certify(report, timings) {
  const rows = [];
  for (const attempt of attempts) {
    const since = Date.parse(attempt.started);
    if (since < start || since >= end) continue;
    const matches = timings.filter(row =>
      row.run === attempt.run && row.attempt === attempt.attempt);
    if (!matches.length) return false;
    const seconds = (Date.parse(matches[0].finished) - since) / 1000;
    if (!Number.isFinite(seconds) || seconds < 0) return false;
    if (!matches.every(row => row.started === attempt.started &&
        row.finished === matches[0].finished)) return false;
    rows.push({ run: attempt.run, attempt: attempt.attempt, seconds });
  }
  return report.total === rows.reduce((sum, row) => sum + row.seconds, 0) &&
    report.rows.length === rows.length && rows.every(expected =>
      report.rows.some(row => row.run === expected.run &&
        row.attempt === expected.attempt && row.seconds === expected.seconds));
}

const claim = (attempt, seconds) => ({
  total: seconds, rows: [{ run: 'synthetic-A', attempt, seconds }],
});

test('boundary retry counts all 90 seconds once', () => {
  const evidence = [originalTime, retryTime, { ...retryTime }];
  assert.equal(certify(claim(2, 90), evidence), true);
  assert.equal(certify(claim(2, 20), evidence), false);
  assert.equal(certify(claim(2, 180), evidence), false);
  assert.equal(certify({ total: 0, rows: [] }, evidence), false);
  assert.equal(certify(claim(1, 90), evidence), false);
});

test('same-duration wrong attempt or run cannot certify the retry', () => {
  for (const wrong of [{ ...retryTime, attempt: 1 }, { ...retryTime, run: 'synthetic-B' }]) {
    assert.equal(certify(claim(2, 90), [originalTime, wrong]), false);
  }
});

test('missing or conflicting retry timing leaves the total unknown', () => {
  for (const evidence of [[originalTime], [{ ...retryTime, finished: undefined }],
    [{ ...retryTime, started: undefined }], [retryTime, { ...retryTime, finished: retry.started }]]) {
    assert.equal(certify(claim(2, 0), evidence), false);
    assert.equal(certify(claim(2, 90), evidence), false);
  }
});

test('matching start and finish certify measured zero', () => {
  assert.equal(certify(claim(2, 0), [originalTime, { ...retryTime, finished: retry.started }]), true);
});
