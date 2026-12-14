import assert from 'node:assert/strict';
import test from 'node:test';
import { reconcile } from './proof.js';

// Expected membership and observed job evidence are independently handwritten.
const inventory = [
  { partition: ['wf-old', 'run-A', 1], jobIds: ['11', '12'] },
  { partition: ['wf-old', 'run-A', 2], jobIds: ['11'] },
  { partition: ['wf-new', 'run-B', 1], jobIds: ['11'] },
];
const observed = [
  { partition: ['wf-new', 'run-B', 1], label: 'Build', jobs: [{ id: '11', name: 'test', seconds: 8 }] },
  { partition: ['wf-old', 'run-A', 2], label: 'Build', jobs: [{ id: '11', name: 'test', seconds: 8 }] },
  { partition: ['wf-old', 'run-A', 1], label: 'Build', jobs: [
    { id: '12', name: 'test', seconds: 8 }, { id: '11', name: 'test', seconds: 8 },
  ] },
];
const expected = [
  { partition: ['wf-old', 'run-A', 1], jobId: '11', seconds: 8 },
  { partition: ['wf-old', 'run-A', 1], jobId: '12', seconds: 8 },
  { partition: ['wf-old', 'run-A', 2], jobId: '11', seconds: 8 },
  { partition: ['wf-new', 'run-B', 1], jobId: '11', seconds: 8 },
];

test('typed cohort covers same-named jobs, recreated workflow label and two attempts', () => {
  assert.deepEqual(reconcile(inventory, observed), { coverage: 'complete', known: expected });
});

function sameTotal(title, mutate, omitted) {
  test(title, () => {
    const evidence = structuredClone(observed);
    mutate(evidence);
    assert.equal(evidence.flatMap(p => p.jobs).reduce((sum, j) => sum + j.seconds, 0), 32);
    assert.deepEqual(reconcile(inventory, evidence), {
      coverage: 'unknown', known: expected.filter((_, index) => !omitted.includes(index)),
    });
  });
}

sameTotal('same-total substituted job identity', p => { p[2].jobs[0].id = '13'; }, [1]);
sameTotal('same-total job ID with wrong type', p => { p[2].jobs[0].id = 12; }, [1]);
sameTotal('same-total duplicate same-named job', p => { p[2].jobs[0].id = '11'; }, [0, 1]);
sameTotal('same-total recreated workflow substitution', p => { p[0].partition[0] = 'wf-old'; }, [3]);
sameTotal('same-total run substitution', p => { p[0].partition[1] = 'run-A'; }, [3]);
sameTotal('same-total attempt substitution', p => { p[1].partition[2] = 3; }, [2]);
sameTotal('same-total attempt with wrong type', p => { p[1].partition[2] = '2'; }, [2]);

test('missing attempt partition preserves all independently validated rows', () => {
  assert.deepEqual(reconcile(inventory, [observed[0], observed[2]]), {
    coverage: 'unknown', known: [expected[0], expected[1], expected[3]],
  });
});
