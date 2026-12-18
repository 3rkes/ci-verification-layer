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
  if (!Array.isArray(run.results) || run.results.length !== inventory.length) return false;
  const remaining = new Set(inventory);
  for (let i = 0; i < run.results.length; i++) {
    if (!Object.hasOwn(run.results, i)) return false;
    const row = run.results[i];
    if (!Array.isArray(row) || row.length !== 2 || !Object.hasOwn(row, 0) || !Object.hasOwn(row, 1)) return false;
    const [attempt, outcome] = row;
    if (!['pass', 'fail'].includes(outcome) || !remaining.delete(attempt)) return false;
  }
  return remaining.size === 0;
}

function validUtcStart(value) {
  if (typeof value !== 'string' || !/^\d{4}-\d{2}-\d{2}T\d{2}:\d{2}:\d{2}Z$/.test(value)) return false;
  // Round-trip to reject dates and hours that Date silently rolls forward.
  const time = Date.parse(value);
  return Number.isFinite(time) && new Date(time).toISOString() === value.replace('Z', '.000Z');
}

function hasRunId(record, key) {
  return record != null && Object.hasOwn(record, key) &&
    typeof record[key] === 'string' && record[key].trim() !== '';
}

function slotStates(runs, proofs, allowLate) {
  const states = { [yesterday]: 'outstanding', [today]: 'outstanding' };
  const receiptsById = new Map();
  for (const run of runs) {
    if (!hasRunId(run, 'id') || !completeRun(run) || !validUtcStart(run.startedAt)) continue;
    const prior = receiptsById.get(run.id);
    if (!prior) {
      receiptsById.set(run.id, { startedAt: run.startedAt, outcomes: new Map(run.results) });
    } else if (prior.startedAt !== run.startedAt ||
        run.results.some(([attempt, outcome]) => prior.outcomes.get(attempt) !== outcome)) {
      // A later duplicate cannot resolve contradictory complete receipts.
      prior.disputed = true;
    }
  }
  for (const [id, { startedAt, disputed }] of receiptsById) {
    if (disputed) continue;
    const slots = new Set(proofs
      .filter(proof => hasRunId(proof, 'run') && proof.run === id)
      .map(proof => Object.hasOwn(proof, 'slot') ? proof.slot : undefined));
    if (slots.size !== 1) continue;
    const [slot] = slots;
    if (typeof slot !== 'string' || !Object.hasOwn(states, slot)) continue;
    const startDate = startedAt.slice(0, 10);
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

const invalidStarts = [
  ['impossible day', '2027-02-29T00:00:00Z'],
  ['hour 24', today + 'T24:00:00Z'],
  ['missing start', undefined],
  ['date only', today],
  ['trailing data', today + 'T00:03:00Zextra'],
  ['offset instead of UTC suffix', today + 'T00:03:00+01:00'],
];

for (const allowLate of [false, true]) {
  for (const [name, startedAt] of invalidStarts) {
    test(`${name} leaves the proven slot outstanding (allowLate=${allowLate})`, () => {
      assert.deepEqual(slotStates([{ ...currentRun, startedAt }], [currentProof], allowLate), neither);
    });

    test(`${name} preserves the valid sibling in either order (allowLate=${allowLate})`, () => {
      const invalid = { ...previousRun, startedAt };
      const todayOnly = { ...neither, [today]: 'complete' };
      for (const runs of [[invalid, currentRun], [currentRun, invalid]]) {
        assert.deepEqual(slotStates(runs, [previousProof, currentProof], allowLate), todayOnly);
      }
    });
  }
}

const [beta, failure, retry] = currentRun.results;
const invalidResults = [
  ['absent results', undefined],
  ['null results', null],
  ['absent row', [beta, undefined, retry]],
  ['null row', [beta, null, retry]],
  ['sparse results', [beta, , retry]],
  ['sparse attempt', [beta, [, 'fail'], retry]],
  ['sparse outcome', [beta, ['alpha/1', ,], retry]],
  ['short row', [beta, ['alpha/1'], retry]],
  ['extra field', [beta, [...failure, 'extra'], retry]],
];

for (const allowLate of [false, true]) {
  test(`reordered failure and passing retry complete today's slot (allowLate=${allowLate})`, () => {
    const run = { ...currentRun, results: [retry, beta, failure] };
    assert.deepEqual(slotStates([run], [currentProof], allowLate), { ...neither, [today]: 'complete' });
  });

  for (const [name, results] of invalidResults) {
    test(`${name} leaves today's slot outstanding (allowLate=${allowLate})`, () => {
      assert.deepEqual(slotStates([{ ...currentRun, results }], [currentProof], allowLate), neither);
    });

    test(`${name} preserves a valid sibling in either order (allowLate=${allowLate})`, () => {
      const invalid = { ...currentRun, results };
      const valid = { ...previousRun, startedAt: yesterday + 'T23:59:00Z' };
      for (const runs of [[invalid, valid], [valid, invalid]]) {
        assert.deepEqual(slotStates(runs, [previousProof, currentProof], allowLate), previousOnly);
      }
    });
  }
}

test('anonymous proof cannot credit a delayed run or suppress a bound sibling', () => {
  const anonymous = { ...previousRun };
  delete anonymous.id;
  const invalidPairs = [
    [anonymous, { slot: yesterday }],
    ...[null, '', '  ', 17].map(id => [{ ...previousRun, id }, { run: id, slot: yesterday }]),
    [Object.assign(Object.create({ id: previousRun.id }), anonymous), previousProof],
    [previousRun, Object.assign(Object.create({ run: previousRun.id }), { slot: yesterday })],
    [previousRun, { ...previousProof, run: ' ' + previousRun.id }],
  ];
  const todayOnly = { ...neither, [today]: 'complete' };
  for (const [run, proof] of invalidPairs) {
    for (const runs of [[run, currentRun], [currentRun, run]]) {
      for (const proofs of [[proof, currentProof], [null, proof, currentProof], [currentProof, proof, null]]) {
        assert.deepEqual(slotStates(runs, proofs, true), todayOnly);
      }
    }
  }
});

test('only a directly proven UTC slot credits a delayed run', () => {
  const run = previousRun.id;
  const invalidProofs = [
    { run },
    { __proto__: { slot: yesterday }, run },
    { run, slot: [yesterday] },
    { run, slot: '2026-12-11' },
  ];
  const todayOnly = { ...neither, [today]: 'complete' };
  for (const invalid of invalidProofs) {
    for (const matching of [[invalid], [invalid, previousProof], [previousProof, invalid]]) {
      for (const runs of [[previousRun, currentRun], [currentRun, previousRun]]) {
        assert.deepEqual(slotStates(runs, [...matching, currentProof], true), todayOnly);
      }
    }
  }
});

test('conflicting complete starts quarantine only the disputed run', () => {
  const onTime = { ...previousRun, startedAt: yesterday + 'T23:59:00Z' };
  const earlier = { ...onTime, startedAt: yesterday + 'T23:58:00Z' };
  const todayOnly = { ...neither, [today]: 'complete' };
  for (const allowLate of [false, true]) {
    assert.deepEqual(slotStates([onTime, { ...onTime }], [previousProof], allowLate), previousOnly);
    for (const other of [earlier, previousRun]) {
      for (const runs of [[onTime, other], [other, onTime]]) {
        assert.deepEqual(slotStates(runs, [previousProof], allowLate), neither);
        assert.deepEqual(slotStates([...runs, currentRun], [previousProof, currentProof], allowLate), todayOnly);
      }
    }
  }
});

for (const allowLate of [false, true]) {
  const sibling = { ...previousRun, startedAt: yesterday + 'T23:59:00Z' };
  const proofs = [previousProof, currentProof];
  const allPassing = { ...currentRun, results: [beta, ['alpha/1', 'pass'], retry] };
  for (const [order, runs] of [
    ['fail then pass', [currentRun, allPassing]],
    ['pass then fail', [allPassing, currentRun]],
  ]) {
    test(`contradictory alpha/1 receipts (${order}) leave only the sibling complete (allowLate=${allowLate})`, () => {
      assert.deepEqual(slotStates(runs, [currentProof], allowLate), neither);
      assert.deepEqual(slotStates([...runs, sibling, runs[0]], proofs, allowLate), previousOnly);
    });
  }

  test(`reordered identical receipts complete both proven slots (allowLate=${allowLate})`, () => {
    const reordered = { ...currentRun, results: [retry, beta, failure] };
    assert.deepEqual(slotStates([currentRun, sibling, reordered], proofs, allowLate), both);
  });
}
