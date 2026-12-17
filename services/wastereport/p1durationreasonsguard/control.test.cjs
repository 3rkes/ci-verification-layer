const { test } = require('node:test');
const assert = require('node:assert/strict');

// Synthetic inputs. Public roster labels are fixed independently of interval validity.
const roster = [
  { label: 'A', id: 'synthetic-private-alfa' },
  { label: 'B', id: 'synthetic-private-bravo' },
  { label: 'C', id: 'synthetic-private-charlie' }
];
const intervals = new Map([
  ['synthetic-private-alfa', { start: 11 }],
  ['synthetic-private-bravo', { start: 20, end: 17 }],
  ['synthetic-private-charlie', { start: 35, end: 35 }]
]);

function syntheticReport(people = roster, byId = intervals) {
  const rows = people.map(({ label, id }) => {
    const { start, end } = byId.get(id);
    if (end === undefined) return { label, reason: 'missing_end', seconds: null };
    if (end < start) return { label, reason: 'end_before_start', seconds: null };
    return { label, reason: 'measured', seconds: end - start };
  });
  return { rows, timed: rows.filter(row => row.seconds !== null).length, observed: rows.length };
}

// Literal acceptance oracle independent of the calculation and input roster.
function accept(report) {
  assert.deepStrictEqual(report, {
    rows: [
      { label: 'A', reason: 'missing_end', seconds: null },
      { label: 'B', reason: 'end_before_start', seconds: null },
      { label: 'C', reason: 'measured', seconds: 0 }
    ],
    timed: 1, observed: 3
  });
  for (const { id } of roster) assert.ok(!JSON.stringify(report).includes(id));
}

test('synthetic PASS: retain all three identities and time only measured zero', () => {
  accept(syntheticReport());
});

for (const [name, corrupt] of [
  ['invent seconds for missing end', r => { r.rows[0].seconds = 0; }],
  ['turn reversed interval into elapsed seconds', r => { r.rows[1].seconds = 3; }],
  ['discard an untimed identity', r => { r.rows.shift(); r.observed--; }],
  ['omit measured zero from timed coverage', r => { r.timed = 0; }],
  ['expose raw identifier', r => { r.rows[0].id = roster[0].id; }]
]) {
  test('synthetic expected rejection: ' + name, () => {
    const report = syntheticReport();
    corrupt(report);
    assert.throws(() => accept(report), assert.AssertionError);
  });
}

const fourRows = [...roster, { label: 'D', id: 'synthetic-private-delta' }];
const entries = [...intervals, ['synthetic-private-delta', { start: 41, end: 48 }]];

function acceptFour(report) {
  assert.deepStrictEqual(report, {
    rows: [
      { label: 'A', reason: 'missing_end', seconds: null },
      { label: 'B', reason: 'end_before_start', seconds: null },
      { label: 'C', reason: 'measured', seconds: 0 },
      { label: 'D', reason: 'measured', seconds: 7 }
    ],
    timed: 2, observed: 4
  });
  const serialized = JSON.stringify(report);
  for (const { id } of fourRows) assert.ok(!serialized.includes(id));
}

test('synthetic PASS: fixed labels retain reasons and 2/4 timed across map orders', () => {
  for (const order of [[0, 1, 2, 3], [3, 2, 1, 0], [1, 0, 3, 2]]) {
    const byId = new Map(order.map(index => entries[index]));
    acceptFour(syntheticReport(fourRows, byId));
  }
});

test('synthetic expected rejection: swapped untimed reasons with 2/4 still timed', () => {
  const report = syntheticReport(fourRows, new Map(entries));
  acceptFour(report);
  const [a, b] = report.rows;
  [a.reason, b.reason] = [b.reason, a.reason];
  assert.throws(() => acceptFour(report), assert.AssertionError);
});
