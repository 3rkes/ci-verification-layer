import assert from 'node:assert/strict';
import { isDeepStrictEqual } from 'node:util';
import test from 'node:test';

// Synthetic only. Each case expects attempts 1 and 2 of one job lane.
// Attempt number gives execution order. Runner and matrix are canonical keys.
const failure = {
  runId: 'run-a', attempt: 1, testedSha: 'a'.repeat(40), workflow: 'checks', jobKey: 'unit',
  runner: 'linux-x64', matrix: 'node=22', unambiguous: true,
  verified: true, terminal: true, outcome: 'failure',
};
const success = { ...failure, attempt: 2, outcome: 'success' };

function compare(deliveries) {
  const slots = new Map();
  for (const row of deliveries) {
    if (![1, 2].includes(row.attempt)) return 'unknown';
    const previous = slots.get(row.attempt);
    if (previous && !isDeepStrictEqual(previous, row)) return 'unknown';
    slots.set(row.attempt, row);
  }

  const first = slots.get(1);
  const second = slots.get(2);
  for (const row of [first, second]) {
    if (row?.verified !== true || row.terminal !== true || row.unambiguous !== true ||
        typeof row.testedSha !== 'string' || !/^[a-f0-9]{40}$/.test(row.testedSha) ||
        !['failure', 'success', 'skipped', 'cancelled'].includes(row.outcome)) {
      return 'unknown';
    }
  }
  const keys = ['runId', 'testedSha', 'workflow', 'jobKey', 'runner', 'matrix'];
  for (const key of keys) {
    if ([first, second].some(row => typeof row[key] !== 'string' || !row[key].trim())) {
      return 'unknown';
    }
  }
  if (keys.some(key => first[key] !== second[key])) return 'incomparable';
  if ([first, second].some(row => ['skipped', 'cancelled'].includes(row.outcome))) {
    return 'incomparable';
  }
  return first.outcome === 'failure' && second.outcome === 'success'
    ? 'observedJobRecovery' : 'noRecovery';
}

function audit(cases) {
  const counts = { observedJobRecovery: 0, noRecovery: 0, incomparable: 0, unknown: 0 };
  for (const deliveries of cases) counts[compare(deliveries)]++;
  return {
    ...counts, expectedPairs: cases.length,
    comparablePairs: counts.observedJobRecovery + counts.noRecovery,
    complete: cases.length > 0 && counts.unknown === 0,
  };
}

for (const [name, rows, expected] of [
  ['verified failure then success', [failure, success], 'observedJobRecovery'],
  ['out-of-order delivery', [success, failure], 'observedJobRecovery'],
  ['duplicate deliveries', [success, failure, failure, success], 'observedJobRecovery'],
  ['conflicting duplicate', [failure, success, { ...success, outcome: 'failure' }], 'unknown'],
  ['missing attempt', [failure], 'unknown'],
  ['success before failure', [{ ...success, attempt: 1 }, { ...failure, attempt: 2 }], 'noRecovery'],
  ['persistent failure', [failure, { ...failure, attempt: 2 }], 'noRecovery'],
  ['skipped first attempt', [{ ...failure, outcome: 'skipped' }, success], 'incomparable'],
  ['unverified failure', [{ ...failure, verified: false }, success], 'unknown'],
]) {
  test(name, () => assert.equal(compare(rows), expected));
}

for (const [name, change, expected] of [
  ['changed tested revision', { testedSha: 'b'.repeat(40) }, 'incomparable'],
  ['abbreviated revision', { testedSha: 'aaaaaaa' }, 'unknown'],
  ['different workflow', { workflow: 'release' }, 'incomparable'],
  ['different logical job', { jobKey: 'integration' }, 'incomparable'],
  ['runner mismatch', { runner: 'linux-arm64' }, 'incomparable'],
  ['matrix mismatch', { matrix: 'node=24' }, 'incomparable'],
  ['missing matrix', { matrix: '' }, 'unknown'],
  ['missing key despite changed revision', { testedSha: 'b'.repeat(40), jobKey: '' }, 'unknown'],
  ['ambiguous job identity', { unambiguous: false }, 'unknown'],
  ['missing logical key', { jobKey: null }, 'unknown'],
  ['cancelled retry', { outcome: 'cancelled' }, 'incomparable'],
  ['nonterminal success', { terminal: false }, 'unknown'],
  ['unverified success', { verified: false }, 'unknown'],
]) {
  test(name, () => assert.equal(compare([failure, { ...success, ...change }]), expected));
}

test('counts comparable pairs once and retains incomplete evidence', () => {
  assert.deepEqual(audit([
    [failure, success, success], [failure, { ...failure, attempt: 2 }],
    [failure, { ...success, outcome: 'cancelled' }], [failure],
  ]), {
    observedJobRecovery: 1, noRecovery: 1, incomparable: 1, unknown: 1,
    expectedPairs: 4, comparablePairs: 2, complete: false,
  });
  assert.equal(audit([[failure, success]]).complete, true);
  assert.equal(audit([]).complete, false);
});

test('TestComparableJobRecovery', () => {
  assert.equal(compare([failure, success]), 'observedJobRecovery', 'same run');
  const crossRun = [failure, { ...success, runId: 'run-b' }];
  assert.equal(compare(crossRun), 'incomparable', 'only the run ID differs');
  assert.equal(audit([crossRun]).comparablePairs, 0);
  assert.equal(compare([{ ...failure, runId: undefined }, success]), 'unknown', 'missing run');
  assert.equal(compare([failure, { ...success, runId: ' ' }]), 'unknown', 'blank run');
  assert.equal(compare([failure, { ...success, runId: ['run-a', 'run-b'] }]),
    'unknown', 'ambiguous run');
});
