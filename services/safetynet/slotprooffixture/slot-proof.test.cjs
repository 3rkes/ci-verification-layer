const assert = require('node:assert/strict');
const { test } = require('node:test');

const yesterday = '2026-12-12';
const today = '2026-12-13';
const workflow = 'synthetic-nightly';
const sha = 'a'.repeat(40);
const inventory = ['alpha/1', 'alpha/2', 'beta/1'];
const previousRun = {
  id: 'run-17', workflow, sha, startedAt: today + 'T00:03:00Z',
  state: 'completed', results: [['beta/1', 'pass'], ['alpha/1', 'fail'], ['alpha/2', 'pass']],
};
const currentRun = { ...previousRun, id: 'run-18', startedAt: today + 'T23:59:00Z' };

// Separate schedule records bind run identities to intended UTC dates.
const previousProof = { run: previousRun.id, slot: yesterday };
const currentProof = { run: currentRun.id, slot: today };

function completeRun(run) {
  if (run.workflow !== workflow || run.sha !== sha || run.state !== 'completed') return false;
  const remaining = new Set(inventory);
  for (const [attempt, outcome] of run.results) {
    if (!['pass', 'fail'].includes(outcome) || !remaining.delete(attempt)) return false;
  }
  return remaining.size === 0;
}

function slotStates(runs, proofs, allowLate) {
  const states = { [yesterday]: 'outstanding', [today]: 'outstanding' };
  for (const run of runs) {
    if (!completeRun(run)) continue;
    const slots = new Set(proofs.filter(proof => proof.run === run.id).map(proof => proof.slot));
    if (slots.size !== 1) continue;
    const [slot] = slots;
    if (!Object.hasOwn(states, slot)) continue;
    const startDate = run.startedAt.slice(0, 10);
    if (startDate === slot || (allowLate && startDate > slot)) states[slot] = 'complete';
  }
  return states;
}

const neither = { [yesterday]: 'outstanding', [today]: 'outstanding' };
const previousOnly = { ...neither, [yesterday]: 'complete' };
const both = { ...previousOnly, [today]: 'complete' };

const cases = [
  ['00:03 and complete results alone leave both slots outstanding', [previousRun], [], true, neither],
  ['proof for another run cannot bind the delayed run', [previousRun], [currentProof], true, neither],
  ['late evidence disallowed even with previous-slot proof', [previousRun], [previousProof], false, neither],
  ['late evidence allowed credits yesterday only', [previousRun], [previousProof], true, previousOnly],
  ['repeated evidence for the same run credits yesterday only',
    [previousRun, previousRun], [previousProof, previousProof], true, previousOnly],
  ['conflicting slot proofs for one run leave both outstanding',
    [previousRun], [previousProof, { ...currentProof, run: previousRun.id }], true, neither],
  ['separate runs with independent proofs complete both slots',
    [previousRun, currentRun], [previousProof, currentProof], true, both],
  ['on-time run can complete today while late evidence is disallowed',
    [previousRun, currentRun], [previousProof, currentProof], false, { ...neither, [today]: 'complete' }],
  ['missing failed attempt leaves the proven slot outstanding',
    [{ ...previousRun, results: previousRun.results.filter(([, outcome]) => outcome === 'pass') }],
    [previousProof], true, neither],
];
for (const [name, runs, proofs, allowLate, expected] of cases) {
  test(name, () => assert.deepEqual(slotStates(runs, proofs, allowLate), expected));
}
