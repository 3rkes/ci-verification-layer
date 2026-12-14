import assert from 'node:assert/strict';
import test from 'node:test';
import { preflight } from './preflight.js';

const run = (firstTraversalPages = 1, secondTraversalPages = 1) =>
  ({ firstTraversalPages, secondTraversalPages });
const plan = { discoveryPages: 1, runs: [run()], olderControls: [] };
const quota = { limit: 60, remaining: 60 };

function check(input, allowance, requests, primaryBudget) {
  assert.deepEqual(preflight(input, allowance), {
    requests, primaryBudget, planningAllowed: primaryBudget === 'fits',
    capture: 'unobserved', timing: 'unmeasured', retry: 'not-scheduled',
  });
}

test('30 runs cost 61 requests across discovery and two traversals, exceeding 60', () => {
  check({ ...plan, runs: Array.from({ length: 30 }, () => run()) }, quota, 61, 'insufficient');
});

test('discovery and asymmetric job pagination each count every page once', () => {
  check({ ...plan, discoveryPages: 3, runs: [run(2, 4), run(3, 1)] }, quota, 13, 'fits');
});

test('older controls add both of their own bounded traversals', () => {
  check({ ...plan, olderControls: [run(2, 3)] }, { limit: 60, remaining: 7 }, 8, 'insufficient');
});

test('remaining below the nominal limit governs feasibility', () => {
  check(plan, { limit: 60, remaining: 2 }, 3, 'insufficient');
});

test('exact fit permits planning only', () => {
  check(plan, { limit: 60, remaining: 3 }, 3, 'fits');
});

test('depleted budget keeps capture unobserved and retry unscheduled', () => {
  check(plan, { limit: 60, remaining: 0 }, 3, 'depleted');
});

test('missing, unknown and invalid allowance snapshots fail closed', () => {
  for (const allowance of [undefined, {}, { remaining: 3 }, { limit: 3 },
    { limit: 2, remaining: 3 }, ...[-1, 1.5, Infinity, '3', null, 2 ** 53].flatMap(
      value => [{ limit: 60, remaining: value }, { limit: value, remaining: 3 }])]) {
    check(plan, allowance, 3, 'unknown');
  }
});

test('unknown pagination on any path prevents planning', () => {
  for (const input of [undefined, { ...plan, discoveryPages: null },
    { ...plan, runs: undefined }, { ...plan, olderControls: undefined },
    { ...plan, runs: [run(null, 1)] }, { ...plan, runs: [run(1, null)] },
    { ...plan, olderControls: [run(null, 1)] }, { ...plan, olderControls: [run(1, null)] }]) {
    check(input, quota, null, 'unknown');
  }
});

test('negative, zero, unsafe, fractional and overflowing page bounds fail closed', () => {
  for (const value of [-1, 0, 2 ** 53, 0.5, Number.MAX_SAFE_INTEGER]) {
    check({ ...plan, runs: [run(1, value)] }, quota, null, 'unknown');
  }
});
