const assert = require('node:assert/strict');
const { test } = require('node:test');
const { isDeepStrictEqual } = require('node:util');

const scope = { repository: 'fixture-repo', run: 'nightly-7', revision: 'revision-a' };
const terminal = { scope, state: 'completed' };
const inventory = [['alpha', 1], ['alpha', 2], ['beta', 1]];

function complete(snapshot, completion) {
  if (!Array.isArray(snapshot?.rows) ||
      !isDeepStrictEqual(snapshot.scope, scope) ||
      !isDeepStrictEqual(completion, terminal)) {
    return false;
  }

  const remaining = new Set(inventory.map(key => JSON.stringify(key)));
  for (const row of snapshot.rows) {
    if (!Array.isArray(row) || row.length !== 3 ||
        !Object.hasOwn(row, 0) || !Object.hasOwn(row, 1) || !Object.hasOwn(row, 2)) {
      return false;
    }
    const { 0: id, 1: attempt, 2: outcome } = row;
    if (typeof id !== 'string' || !Number.isSafeInteger(attempt) ||
        !['pass', 'fail'].includes(outcome) ||
        !remaining.delete(JSON.stringify([id, attempt]))) {
      return false;
    }
  }
  return remaining.size === 0;
}

const passes = [['alpha', 2, 'pass'], ['beta', 1, 'pass']];
const history = [['alpha', 1, 'fail'], ...passes];
const other = { ...scope, run: 'nightly-8' };

const cases = [
  ['failed attempt and retry retained', history, scope, terminal, true],
  ['all IDs pass but earlier attempt absent', passes, scope, terminal, false],
  ['snapshot alone claims completion', history, scope, null, false],
  ['run still active', history, scope, { scope, state: 'running' }, false],
  ['terminal belongs to another run', history, scope, { ...terminal, scope: other }, false],
  ['snapshot belongs to another run', history, other, terminal, false],
  ['duplicate attempt', [...history, history[0]], scope, terminal, false],
  ['unexpected attempt', [...history, ['beta', 2, 'pass']], scope, terminal, false],
  ['attempt still active', [...passes, ['alpha', 1, 'running']], scope, terminal, false],
];

for (const [name, rows, snapshotScope, completion, expected] of cases) {
  test(name, () => {
    const snapshot = { scope: snapshotScope, rows, completed: true };
    assert.equal(complete(snapshot, completion), expected);
  });
}

const invalidSnapshots = [
  ['null snapshot', null],
  ['missing snapshot', undefined],
  ['null rows', { scope, rows: null }],
  ['missing rows', { scope }],
  ['empty rows', { scope, rows: [] }],
  ['sparse rows', { scope, rows: [, ...history] }],
  ['short tuple', { scope, rows: [['alpha', 1], ...passes] }],
  ['long tuple', { scope, rows: [[...history[0], 'extra'], ...passes] }],
];

for (const [name, snapshot] of invalidSnapshots) {
  test(`matching terminal proof cannot certify ${name}`, () => {
    assert.equal(complete(snapshot, terminal), false);
  });
}

test('reordered inventory verifies with original failure after passing retry', () => {
  assert.equal(complete({ scope, rows: [...passes, history[0]] }, terminal), true);
});

test('passing retry alone cannot certify inventory', () => {
  assert.equal(complete({ scope, rows: [passes[0]] }, terminal), false);
});

test('only primitive inventory identities certify completion', () => {
  const [id, attempt, outcome] = history[0];
  for (const [name, row] of [
    ['boxed ID', [Object(id), attempt, outcome]],
    ['boxed ordinal', [id, Object(attempt), outcome]],
    ['ID alias', [{ toJSON: () => id }, attempt, outcome]],
    ['ordinal alias', [id, { toJSON: () => attempt }, outcome]],
    ['BigInt ordinal', [id, BigInt(attempt), outcome]],
  ]) {
    assert.equal(complete({ scope, rows: [row, ...passes] }, terminal), false, name);
  }
});

test('matching terminal proof cannot certify inherited tuple slots', () => {
  for (const slot of [0, 1, 2]) {
    const row = [...history[0]];
    delete row[slot];
    Object.setPrototypeOf(row, history[0]);
    assert.equal(complete({ scope, rows: [row, ...passes] }, terminal), false, `slot ${slot}`);
  }
});

test('nightly completion distinguishes a retained failure from an unknown total', () => {
  const decision = { alpha: 'skipped', beta: 'selected' };

  function compare(snapshot, completion) {
    const exact = complete(snapshot, completion);
    let lowerBound = 0;
    if (Array.isArray(snapshot?.rows) && isDeepStrictEqual(snapshot.scope, scope)) {
      for (const [id, attempt] of inventory) {
        if (decision[id] === 'skipped' && snapshot.rows.some(row =>
          Array.isArray(row) && row.length === 3 &&
          Object.hasOwn(row, 0) && Object.hasOwn(row, 1) && Object.hasOwn(row, 2) &&
          row[0] === id && row[1] === attempt && row[2] === 'fail')) {
          lowerBound++;
        }
      }
    }
    return { lowerBound, total: exact ? lowerBound : null };
  }

  const [failure, retry, beta] = history;
  const invalid = [['alpha', 99, 'fail'], ['alpha', '2', 'fail'], null];
  const mixed = [failure, [...failure], ...invalid, retry, beta];
  const reordered = [retry, beta, failure];
  const flakyRetry = Object.assign(['alpha', 2, 'fail'], { flaky: true });
  for (const [name, rows, snapshotScope, completion, lowerBound, total] of [
    ['invalid failures only', invalid, scope, terminal, 0, null],
    ['duplicate failure before invalid rows', mixed, scope, terminal, 1, null],
    ['duplicate failure after invalid rows', [...mixed].reverse(), scope, terminal, 1, null],
    ['reordered retry', reordered, scope, terminal, 1, 1],
    ['selected failure', [retry, ['beta', 1, 'fail'], failure], scope, terminal, 1, 1],
    ['distinct failures including flaky retry', [flakyRetry, beta, failure], scope, terminal, 2, 2],
    ['both failures with invalid rows', [failure, ...invalid, flakyRetry, beta], scope, terminal, 2, null],
    ['missing beta', [retry, failure], scope, terminal, 1, null],
    ['missing terminal proof', reordered, scope, null, 1, null],
    ['passing retry alone', [retry], scope, terminal, 0, null],
    ['foreign run', reordered, other, terminal, 0, null],
    ['complete all-pass', [...passes, ['alpha', 1, 'pass']], scope, terminal, 0, 0],
  ]) {
    const snapshot = { scope: snapshotScope, rows };
    const inputs = { snapshot, completion, decision, inventory };
    const before = structuredClone(inputs);
    assert.deepEqual(compare(snapshot, completion), { lowerBound, total }, name);
    assert.deepEqual(inputs, before, name);
  }
});
