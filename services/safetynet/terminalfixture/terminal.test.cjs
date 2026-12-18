const test = require('node:test');
const assert = require('node:assert/strict');

// Fixed by the synthetic schedule before any notice arrives.
const expected = Object.freeze({
  repository: 'fixture/repo', workflow: 'nightly', head: 'a'.repeat(40),
  runner: 'pytest', run: 'run-17', attempt: 'attempt-2',
});
const notice = { ...expected, delivery: 'delivery-1', status: 'completed', conclusion: 'success' };
const execution = { ...expected, terminal: true, testId: 'test_checkout', outcome: 'passed' };

function recorded(record, key) {
  const field = Object.getOwnPropertyDescriptor(record, key);
  return field && Object.hasOwn(field, 'value') ? field.value : undefined;
}

function observe(target, notices, proofs) {
  const matches = record => Object.keys(expected).every(key =>
    typeof target[key] === 'string' && target[key].trim().length > 0 && record?.[key] === target[key]);
  const deliveries = new Set(notices.filter(record => matches(record) &&
    record.status === 'completed' && typeof record.delivery === 'string' &&
    record.delivery.trim().length > 0).map(record => record.delivery));
  const executed = proofs.some(record => {
    if (!matches(record) || recorded(record, 'terminal') !== true) return false;
    const testId = recorded(record, 'testId');
    return typeof testId === 'string' && testId.trim().length > 0 &&
      ['passed', 'failed', 'error'].includes(recorded(record, 'outcome'));
  });
  return { deliveries: deliveries.size, executed };
}

test('a completion notice alone leaves execution outstanding, including on redelivery', () => {
  const outstanding = { deliveries: 1, executed: false };
  assert.deepEqual(observe(expected, [notice], []), outstanding);
  assert.deepEqual(observe(expected, [notice, { ...notice }], []), outstanding);
  assert.deepEqual(observe(expected, [{ ...notice, ...execution }], []), outstanding);
});

test('independent terminal results establish execution for the expected attempt', () => {
  for (const outcome of ['passed', 'failed', 'error']) {
    assert.deepEqual(observe(expected, [notice], [{ ...execution, outcome }]),
      { deliveries: 1, executed: true });
  }
});

test('execution requires directly recorded terminal, testId and outcome without reading getters', () => {
  const notices = [notice, { ...notice }, { ...notice, delivery: 'delivery-2' }];
  const check = (proof, executed, label) =>
    assert.deepEqual(observe(expected, notices, [proof]), { deliveries: 2, executed }, label);

  check(execution, true, 'ordinary proof');
  check(Object.assign(Object.create(null), execution), true, 'null-prototype proof');
  for (const key of ['terminal', 'testId', 'outcome']) {
    const inherited = { ...execution };
    delete inherited[key];
    Object.setPrototypeOf(inherited, { [key]: execution[key] });
    check(inherited, false, 'inherited ' + key);

    let reads = 0;
    const computed = { ...execution, get [key]() { reads++; return execution[key]; } };
    check(computed, false, 'computed ' + key);
    assert.equal(reads, 0, key);
  }
});

for (const key of Object.keys(expected)) {
  test('rejects mismatched or absent ' + key + ' even when the receipt agrees with the proof', () => {
    for (const value of [expected[key] + '-other', undefined]) {
      assert.equal(observe(expected, [{ ...notice, [key]: value }],
        [{ ...execution, [key]: value }]).executed, false);
    }
  });
}

test('incomplete, skipped and unidentified results leave execution outstanding', () => {
  for (const patch of [{ terminal: false }, { outcome: 'skipped' }, { outcome: undefined }, { testId: '' }]) {
    assert.equal(observe(expected, [notice], [{ ...execution, ...patch }]).executed, false);
  }
});

test('only identified completed notices count as deliveries', () => {
  const queued = { ...notice, status: 'queued' };
  const invalid = [
    { ...expected, status: 'completed' },
    ...['', '  ', 17, Object('wrapped')].map(delivery => ({ ...notice, delivery })),
    { ...notice, status: 'in_progress', delivery: 'running' },
    { ...notice, attempt: 'other', delivery: 'unrelated' },
    queued,
  ];
  const second = { ...notice, delivery: 'delivery-2' };
  const mixed = [...invalid, notice, { ...notice }, second, { ...second }];
  for (const notices of [mixed, [...mixed].reverse()]) {
    assert.deepEqual(observe(expected, notices, []), { deliveries: 2, executed: false });
  }
  assert.deepEqual(observe(expected, invalid, []), { deliveries: 0, executed: false });
  assert.deepEqual(observe(expected, invalid, [{ ...execution, outcome: 'failed' }]),
    { deliveries: 0, executed: true });
});

test('blank scheduled coordinates cannot establish delivery or execution', () => {
  for (const key of Object.keys(expected)) {
    for (const value of ['', ' ', '\t\n', undefined, null, 17, Object('wrapped')]) {
      const target = { ...expected, [key]: value };
      assert.deepEqual(observe(target, [{ ...notice, ...target }], [{ ...execution, ...target }]),
        { deliveries: 0, executed: false }, key);
    }

    // Whitespace matters for identity, even though whitespace alone is invalid.
    const target = { ...expected, [key]: ` ${expected[key]} ` };
    assert.deepEqual(observe(target, [notice], [execution]),
      { deliveries: 0, executed: false }, key);
    assert.deepEqual(observe(target, [{ ...notice, ...target }], []),
      { deliveries: 1, executed: false }, key);
    assert.deepEqual(observe(target, [], [{ ...execution, ...target }]),
      { deliveries: 0, executed: true }, key);
  }
});
