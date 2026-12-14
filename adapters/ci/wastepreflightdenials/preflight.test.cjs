const assert = require('node:assert/strict');
const test = require('node:test');

const runReadUnits = 2;
const jobReadUnits = 1;
const maximumAllowance = 4;

function preflight({ mode, allowance, retention }, hooks) {
  if (mode !== 'synthetic-read') return 'missing_explicit_mode';
  if (!Number.isSafeInteger(allowance) || allowance > maximumAllowance ||
      allowance < runReadUnits + jobReadUnits) {
    return 'insufficient_evidence_budget';
  }
  if (retention !== 'known') return 'unknown_retention';

  hooks.readRuns();
  hooks.readJobs();
  return 'ready';
}

const valid = { mode: 'synthetic-read', allowance: 3, retention: 'known' };

function check(input, expectedStatus, expectedCalls = []) {
  const calls = [];
  const status = preflight(input, {
    readRuns() { calls.push('readRuns'); },
    readJobs() { calls.push('readJobs'); }
  });
  assert.equal(status, expectedStatus);
  assert.deepEqual(calls, expectedCalls);
}

test('requires the explicit fictional mode', () => {
  check({ allowance: 3, retention: 'known' }, 'missing_explicit_mode');
  check({ ...valid, mode: 'automatic' }, 'missing_explicit_mode');
});

test('a budget covering only the first read calls neither hook', () => {
  for (const allowance of [0, 1, 2]) {
    check({ ...valid, allowance }, 'insufficient_evidence_budget');
  }
});

test('absent and invalid allowances fail closed', () => {
  check({ mode: valid.mode, retention: 'known' }, 'insufficient_evidence_budget');
  for (const allowance of [undefined, null, false, '3', [3], 3n, NaN, Infinity, -Infinity, -1, 3.5, 5, Number.MAX_SAFE_INTEGER + 1]) {
    check({ ...valid, allowance }, 'insufficient_evidence_budget');
  }
});

test('absent or unrecognized retention blocks both reads', () => {
  check({ mode: valid.mode, allowance: 3 }, 'unknown_retention');
  check({ ...valid, retention: 'unknown' }, 'unknown_retention');
});

test('missing mode takes precedence over budget and retention', () => {
  check({}, 'missing_explicit_mode');
  check({ allowance: 3 }, 'missing_explicit_mode');
  check({ retention: 'known' }, 'missing_explicit_mode');
});

test('insufficient budget takes precedence over unknown retention', () => {
  check({ mode: valid.mode, allowance: 2 }, 'insufficient_evidence_budget');
});

test('exact and maximum allowances call both hooks once in order', () => {
  for (const allowance of [3, 4]) {
    check({ ...valid, allowance }, 'ready', ['readRuns', 'readJobs']);
  }
});
