import test from 'node:test';
import assert from 'node:assert/strict';
import { assess } from './proof.mjs';

const expected = 'Fixture::A';
const job = { jobId: 'fake-job-1', timingVerified: true, durationMs: 19 };

for (const [id, durationMs, fields, eligibility, reason] of [
  ['fake-job-1', 19, {}, 'unknown', 'absent-label'],
  ['fake-job-2', 0, { runnerLabel: '' }, 'unknown', 'empty-label'],
  ['fake-job-3', 41, { runnerLabel: 'fixture::a' }, 'ineligible', 'mismatched-label'],
  ['fake-job-4', 0, { runnerLabel: expected }, 'fictionally-eligible', 'exact-label'],
]) {
  test(reason + ' retains synthetic job identity and verified timing', () => {
    assert.deepEqual(assess({ ...job, jobId: id, durationMs, ...fields }, expected),
      { jobId: id, durationMs, eligibility, reason });
  });
}

test('malformed supplied labels stay unknown without coercion or disclosure', () => {
  for (const runnerLabel of [undefined, null, false, 7, [expected], '  ',
    { toString() { throw Error('coercion'); } }]) {
    assert.deepEqual(assess({ ...job, runnerLabel }, expected), {
      jobId: job.jobId, durationMs: 19, eligibility: 'unknown', reason: 'invalid-label',
    });
  }
  const accessor = { ...job, get runnerLabel() { throw Error('accessor'); } };
  assert.equal(assess(accessor, expected).reason, 'invalid-label');
});

test('opaque comparisons preserve whitespace and Unicode distinctions', () => {
  for (const [runnerLabel, expectation] of [[' ' + expected, expected], ['é', 'e\u0301']]) {
    assert.equal(assess({ ...job, runnerLabel }, expectation).reason, 'mismatched-label');
  }
});

test('uncertain expectations cannot establish eligibility', () => {
  for (const expectation of [undefined, null, '', ' ', [expected], 1]) {
    assert.equal(assess({ ...job, runnerLabel: expected }, expectation).reason, 'invalid-expectation');
  }
});

test('invalid duration or uncertain timing cannot establish eligibility', () => {
  for (const overrides of [{ timingVerified: 'true' }, { timingVerified: false },
    ...[undefined, '0', false, -1, 0.5, NaN, Infinity, 2 ** 53].map(durationMs => ({ durationMs }))]) {
    assert.deepEqual(assess({ ...job, runnerLabel: expected, ...overrides }, expected), {
      jobId: job.jobId, durationMs: null, eligibility: 'unknown', reason: 'unverified-timing',
    });
  }
});

test('rejects malformed identity and inherited or proxy evidence', () => {
  for (const input of [null, [], Object.create(job), new Proxy(job, {}), { jobId: 1 },
    { ...job, get jobId() { throw Error('accessor'); } }]) {
    assert.throws(() => assess(input, expected), TypeError);
  }
});
