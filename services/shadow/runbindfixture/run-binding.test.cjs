const test = require('node:test');
const assert = require('node:assert/strict');

const cart = 'civ_11111111111111111111111111111111';
const login = 'civ_22222222222222222222222222222222';
const catalog = [cart, login];
const job = {
  repo: 'example/widgets', head_sha: 'a'.repeat(40), runner: 'pytest',
  inventory_id: 'inventory-7', decision_id: 'decision-7', pr: 17,
  run_id: 'run-11', run_attempt_id: 'attempt-1'
};
// Independent coordinator ledger, including the passing retry of login.
const expectedAttempts = [[cart, 1], [login, 1], [login, 2]];
const key = (alias, attempt) => JSON.stringify([alias, attempt]);
const expected = new Set(expectedAttempts.map(([alias, attempt]) => key(alias, attempt)));
const bound = record => record && Object.keys(job).every(field => record[field] === job[field]);

function sample() {
  return {
    prepared: { ...job, aliases: [login, cart], selectedAliases: [cart] },
    fullRun: { ...job, terminalFullSuite: true, deliveryComplete: true },
    events: [
      { ...job, test_id: cart, test_attempt: 1, outcome: 'passed' },
      { ...job, test_id: login, test_attempt: 1, outcome: 'failed' },
      { ...job, test_id: login, test_attempt: 2, outcome: 'passed' }
    ]
  };
}

// Test-only stand-in for the prepared inventory and full-run comparison.
function compare({ prepared, fullRun, events }) {
  const aliases = prepared?.aliases;
  const inventoryMatches = bound(prepared) && Array.isArray(aliases)
    && aliases.length === catalog.length && catalog.every(alias => aliases.includes(alias));
  const selected = prepared?.selectedAliases;
  // Inventory completeness gates totals, but attribution still needs the prepared job.
  const decisionMatches = Object.keys(job).every(field =>
    field === 'inventory_id' || prepared?.[field] === job[field]);
  const validSelection = decisionMatches && Array.isArray(selected)
    && new Set(selected).size === selected.length
    && [...selected].every(alias => catalog.includes(alias));
  const skipped = new Set(validSelection ? catalog.filter(alias => !selected.includes(alias)) : []);
  const seen = new Map();
  let complete = validSelection && inventoryMatches && bound(fullRun)
    && fullRun.terminalFullSuite === true && fullRun.deliveryComplete === true;
  const missedAttempts = new Set();
  for (const event of events) {
    if (event === null || typeof event !== 'object' || Array.isArray(event)) {
      complete = false;
      continue;
    }
    const { test_id: alias, test_attempt: attempt } = event;
    if (typeof alias !== 'string' || !Number.isSafeInteger(attempt) || attempt < 1) {
      complete = false;
      continue;
    }
    const id = key(alias, attempt);
    if (!bound(event) || !expected.has(id) || !['passed', 'failed', 'error'].includes(event.outcome)) {
      complete = false;
      continue;
    }
    if (skipped.has(alias) && event.outcome !== 'passed') missedAttempts.add(id);
    if (seen.has(id)) {
      if (seen.get(id) !== event.outcome) complete = false;
      continue;
    }
    seen.set(id, event.outcome);
  }
  const observedMisses = missedAttempts.size;
  return { observedMisses, total: complete && seen.size === expected.size ? observedMisses : null };
}

test('exact catalog and complete attempt ledger certify one miss across retry and redelivery', () => {
  const data = sample();
  data.events.push({ ...data.events[1] });
  assert.deepEqual(compare(data), { observedMisses: 1, total: 1 });
});

for (const [field, foreign] of [['decision_id', 'decision-8'], ['head_sha', 'b'.repeat(40)]]) {
  test(`foreign or missing prepared ${field} cannot attribute misses or certify totals`, () => {
    const data = sample();
    data.prepared[field] = foreign;
    assert.deepEqual(compare(data), { observedMisses: 0, total: null });
    delete data.prepared[field];
    assert.deepEqual(compare(data), { observedMisses: 0, total: null });
  });
}

test('matching decision retains a failed omission without a complete inventory', () => {
  const data = sample();
  data.prepared.aliases = [cart];
  assert.deepEqual(compare(data), { observedMisses: 1, total: null });
  delete data.prepared.aliases;
  assert.deepEqual(compare(data), { observedMisses: 1, total: null });
});

test('prepared selection determines which bound failures are misses', () => {
  const data = sample();
  const [cartAttempt, loginAttempt, retry] = data.events;
  for (const [selection, bothFailed, onlyLoginFailed] of [
    [[cart, login], 0, 0],
    [[], 2, 1],
    [[cart], 1, 1],
    [[login], 1, 0]
  ]) {
    data.prepared.selectedAliases = selection;
    cartAttempt.outcome = 'failed';
    data.events = [cartAttempt, loginAttempt, retry];
    assert.deepEqual(compare(data), { observedMisses: bothFailed, total: bothFailed });
    data.events.push({ ...loginAttempt }, { ...retry });
    assert.deepEqual(compare(data), { observedMisses: bothFailed, total: bothFailed });

    cartAttempt.outcome = 'passed';
    assert.deepEqual(compare(data), { observedMisses: onlyLoginFailed, total: onlyLoginFailed });
  }

  cartAttempt.outcome = 'failed';
  delete data.prepared.selectedAliases;
  const unknown = { observedMisses: 0, total: null };
  assert.deepEqual(compare(data), unknown);
  for (const invalid of [null, cart, [cart, cart], ['civ_' + '3'.repeat(32)], Array(1)]) {
    data.prepared.selectedAliases = invalid;
    assert.deepEqual(compare(data), unknown);
  }
});

for (const [name, change] of [
  ['unregistered catalog alias', d => { d.prepared.aliases[0] = 'civ_' + '3'.repeat(32); }],
  ['duplicate catalog alias', d => { d.prepared.aliases[0] = cart; }],
  ['missing retry', d => { d.events.pop(); }],
  ['foreign inner attempt', d => { d.events[2].run_attempt_id = 'attempt-2'; }],
  ['missing inner attempt', d => { delete d.events[2].run_attempt_id; }],
  ['foreign test attempt', d => { d.events[2].test_attempt = 3; }],
  ['missing completion', d => { delete d.fullRun.terminalFullSuite; }],
  ['incomplete delivery', d => { d.fullRun.deliveryComplete = false; }],
  ['conflicting redelivery', d => { d.events.push({ ...d.events[1], outcome: 'passed' }); }],
  ['shared stale inventory', d => { d.prepared.inventory_id = d.fullRun.inventory_id = 'old'; }]
]) {
  test(name + ' withholds total and retains independently bound miss', () => {
    const data = sample();
    change(data);
    assert.deepEqual(compare(data), { observedMisses: 1, total: null });
  });
}

test('foreign or missing run binding cannot certify even an apparent zero', () => {
  for (const field of Object.keys(job)) {
    for (const replacement of [undefined, 'foreign']) {
      const data = sample();
      data.events[1].outcome = 'passed';
      for (const record of [data.fullRun, data.prepared, ...data.events]) record[field] = replacement;
      assert.deepEqual(compare(data), { observedMisses: 0, total: null }, field);
    }
  }
});

test('conflicting delivery order retains observed failure', () => {
  for (const outcome of ['failed', 'error']) {
    const [selected, original, retry] = sample().events;
    const pass = { ...original, outcome: 'passed' };
    const failure = { ...original, outcome };
    for (const pair of [[pass, failure], [failure, pass]]) {
      const data = sample();
      const boundRetry = { ...retry };
      data.events = [{ ...selected, outcome: 'failed' }, ...pair, boundRetry];
      assert.deepEqual(compare(data), { observedMisses: 1, total: null });

      data.events.push(...pair, { ...failure, test_attempt: 3 },
        { ...retry, run_attempt_id: 'foreign', outcome });
      assert.deepEqual(compare(data), { observedMisses: 1, total: null });

      boundRetry.outcome = 'failed';
      assert.deepEqual(compare(data), { observedMisses: 2, total: null });
    }
  }
});

test('only primitive event coordinates can satisfy scheduled attempts', () => {
  const data = sample();
  const [selected, failure, retry] = data.events;
  const incomplete = { observedMisses: 1, total: null };
  for (const replacement of [
    { ...retry, test_attempt: new Number(2) },
    { ...retry, test_attempt: { toJSON: () => 2 } },
    { ...retry, test_id: { toJSON: () => login } },
    Object.assign([], retry)
  ]) {
    data.events = [selected, failure, replacement];
    assert.deepEqual(compare(data), incomplete);
    replacement.outcome = 'failed';
    assert.deepEqual(compare(data), incomplete);
  }

  for (const pair of [[null, failure], [failure, null]]) {
    data.events = [selected, ...pair, retry];
    assert.deepEqual(compare(data), incomplete);
  }

  data.events = [selected, failure, retry, { ...retry }];
  assert.deepEqual(compare(data), { observedMisses: 1, total: 1 });
  failure.outcome = 'passed';
  assert.deepEqual(compare(data), { observedMisses: 0, total: 0 });
  data.events.push({ ...retry, test_attempt: 2n, outcome: 'failed' });
  assert.deepEqual(compare(data), { observedMisses: 0, total: null });
});
