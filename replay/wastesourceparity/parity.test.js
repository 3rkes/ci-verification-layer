import assert from 'node:assert/strict';
import test from 'node:test';

// Each synthetic source supplies its own count and [run, attempt, seconds] rows.
function compareListings(left, right) {
  function index(source) {
    const attempts = new Map();
    for (const row of source.rows) {
      const [run, attempt, seconds] = row;
      const key = JSON.stringify([run, attempt]);
      if (!attempts.has(key)) {
        attempts.set(key, row);
      } else if (attempts.get(key)?.[2] !== seconds) {
        // A conflicting delivery permanently disqualifies this attempt.
        attempts.set(key, null);
      }
    }
    return attempts;
  }
  const first = index(left);
  const second = index(right);
  const retained = [];
  for (const [key, row] of first) {
    if (row && second.get(key)?.[2] === row[2]) retained.push(row);
  }
  const seconds = retained.reduce((sum, row) => sum + row[2], 0);
  const complete = [left, right].every(source =>
    source.count === retained.length && source.rows.length === retained.length)
    && first.size === retained.length && second.size === retained.length;
  return { retained, verifiedSeconds: seconds, status: complete ? 'measured' : 'unknown',
    denominatorSeconds: complete ? seconds : null };
}

test('same count and seconds with a substituted retry retain only verified attempts', () => {
  const ledger = { count: 3, rows: [['alpha', 1, 45], ['beta', 1, 15], ['beta', 2, 30]] };
  const roster = { count: 3, rows: [['beta', 3, 30], ['alpha', 1, 45], ['beta', 1, 15]] };
  for (const source of [ledger, roster]) {
    assert.equal(source.count, 3);
    assert.equal(source.rows.reduce((sum, row) => sum + row[2], 0), 90);
  }
  assert.deepEqual(compareListings(ledger, roster), {
    retained: [['alpha', 1, 45], ['beta', 1, 15]], verifiedSeconds: 60,
    status: 'unknown', denominatorSeconds: null
  });
});

test('disjoint zero-second attempts leave the denominator unknown', () => {
  assert.deepEqual(compareListings(
    { count: 1, rows: [['gamma', 1, 0]] }, { count: 1, rows: [['gamma', 2, 0]] }
  ), { retained: [], verifiedSeconds: 0, status: 'unknown', denominatorSeconds: null });
});

test('matching zero-second attempts establish a measured zero denominator', () => {
  assert.deepEqual(compareListings(
    { count: 1, rows: [['delta', 1, 0]] }, { count: 1, rows: [['delta', 1, 0]] }
  ), { retained: [['delta', 1, 0]], verifiedSeconds: 0, status: 'measured', denominatorSeconds: 0 });
});

test('exact redelivery on either source retains each verified attempt once', () => {
  const clean = { count: 2, rows: [['alpha', 1, 45], ['beta', 1, 15]] };
  const duplicate = { count: 2, rows: [['alpha', 1, 45], ['alpha', 1, 45], ['beta', 1, 15]] };
  const expected = {
    retained: [['alpha', 1, 45], ['beta', 1, 15]], verifiedSeconds: 60,
    status: 'unknown', denominatorSeconds: null
  };
  assert.deepEqual(compareListings(duplicate, clean), expected);
  assert.deepEqual(compareListings(clean, duplicate), expected);
});

test('conflicting durations on either source quarantine the attempt in either row order', () => {
  const clean = { count: 2, rows: [['alpha', 1, 45], ['beta', 1, 15]] };
  const expected = {
    retained: [['beta', 1, 15]], verifiedSeconds: 15,
    status: 'unknown', denominatorSeconds: null
  };
  for (const durations of [[45, 50], [50, 45], [45, 50, 45]]) {
    const rows = durations.map(seconds => ['alpha', 1, seconds]);
    rows.push(['beta', 1, 15]);
    const disputed = { count: 2, rows };
    assert.deepEqual(compareListings(disputed, clean), expected);
    assert.deepEqual(compareListings(clean, disputed), expected);
  }
});
