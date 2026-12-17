const assert = require('node:assert/strict');
const { test } = require('node:test');
const { types: { isProxy } } = require('node:util');

const scope = { repository: 'fixture-repo', run: 'nightly-7', revision: 'revision-a' };
const terminal = { scope, state: 'completed' };
const inventory = [['alpha', 1], ['alpha', 2], ['beta', 1]];

const decision = { alpha: 'skipped', beta: 'selected' };

function plain(value, prototype) {
  return value !== null && typeof value === 'object' && !isProxy(value) &&
    Object.getPrototypeOf(value) === prototype;
}

function field(object, key) {
  return Object.getOwnPropertyDescriptor(object, key)?.value;
}

function matchesScope(value) {
  return plain(value, Object.prototype) && Reflect.ownKeys(value).length === 3 &&
    Object.keys(scope).every(key => field(value, key) === scope[key]);
}

function plainArray(value) {
  return plain(value, Array.prototype) && Array.isArray(value);
}

function compare(snapshot, completion) {
  if (!plain(snapshot, Object.prototype) || !matchesScope(field(snapshot, 'scope'))) {
    return { lowerBound: 0, total: null };
  }
  const rows = field(snapshot, 'rows');
  if (!plainArray(rows)) return { lowerBound: 0, total: null };

  // Read only own data slots. A repeated attempt invalidates proof but cannot erase a failure.
  const outcomes = new Map();
  let valid = rows.length === inventory.length && Reflect.ownKeys(snapshot).every(key =>
    key === 'scope' || key === 'rows' ||
    (key === 'completed' && field(snapshot, key) === true));
  for (const index of Reflect.ownKeys(rows)) {
    if (index === 'length') continue;
    if (typeof index !== 'string' || !/^(0|[1-9]\d*)$/.test(index) || Number(index) >= rows.length) {
      valid = false;
      continue;
    }
    const row = field(rows, index);
    if (!plainArray(row) || row.length !== 3) {
      valid = false;
      continue;
    }
    if (!Reflect.ownKeys(row).every(key => ['0', '1', '2', 'length'].includes(key) ||
        (key === 'flaky' && typeof field(row, key) === 'boolean'))) {
      valid = false;
    }
    const id = field(row, 0);
    const attempt = field(row, 1);
    const outcome = field(row, 2);
    const key = inventory.find(([name, ordinal]) => name === id && ordinal === attempt);
    if (!key || (outcome !== 'pass' && outcome !== 'fail')) {
      valid = false;
      continue;
    }
    if (outcomes.has(key)) valid = false;
    if (outcomes.get(key) !== 'fail') outcomes.set(key, outcome);
  }

  const exact = valid && outcomes.size === inventory.length &&
    plain(completion, Object.prototype) && Reflect.ownKeys(completion).length === 2 &&
    matchesScope(field(completion, 'scope')) && field(completion, 'state') === terminal.state;
  let lowerBound = 0;
  for (const [[id], outcome] of outcomes) {
    if (decision[id] === 'skipped' && outcome === 'fail') lowerBound++;
  }
  return { lowerBound, total: exact ? lowerBound : null };
}

function complete(snapshot, completion) {
  return compare(snapshot, completion).total !== null;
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

test('completion and omitted failure totals use the same indexed evidence', () => {
  const pass = ['alpha', 1, 'pass'];
  for (const [name, rows, proof, lowerBound, total] of [
    ['all pass', [pass, ...passes], terminal, 0, 0],
    ['incomplete roster', passes, terminal, 0, null],
    ['incomplete proof', history, null, 1, null],
    ['conflicting outcomes', [...history, pass], terminal, 1, null],
    ['ambiguous rows', Object.assign([...history], { extra: true }), terminal, 1, null],
    ['ambiguous tuple', [Object.assign([...history[0]], { extra: true }), ...passes], terminal, 1, null],
    ['missing slot', [history[0], , passes[1]], terminal, 1, null],
  ]) {
    const snapshot = { scope, rows };
    const before = structuredClone({ snapshot, proof });
    assert.deepEqual(compare(snapshot, proof), { lowerBound, total }, name);
    assert.deepEqual({ snapshot, proof }, before, name);
  }
});

test('an incomplete snapshot retains failures without certifying an exact total', () => {
  const reordered = [...passes, history[0]];
  const allPass = [...passes, ['alpha', 1, 'pass']];
  for (const [name, rows, marker, proof, lowerBound, total] of [
    ['failure before retry', history, { completed: false }, terminal, 1, null],
    ['retry before failure', reordered, { completed: false }, terminal, 1, null],
    ['incomplete all-pass', allPass, { completed: false }, terminal, 0, null],
    ['confirmed history', reordered, { completed: true }, terminal, 1, 1],
    ['unmarked all-pass', allPass, {}, terminal, 0, 0],
    ['missing terminal proof', reordered, { completed: true }, null, 1, null],
  ]) {
    const snapshot = { scope, rows, ...marker };
    const inputs = { snapshot, proof, decision, inventory };
    const before = structuredClone(inputs);
    assert.deepEqual(compare(snapshot, proof), { lowerBound, total }, name);
    assert.equal(complete(snapshot, proof), total !== null, name);
    assert.deepEqual(inputs, before, name);
  }
});
