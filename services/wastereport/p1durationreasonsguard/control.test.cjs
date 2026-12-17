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
    const record = byId.get(id);
    if (record == null) return { label, reason: 'missing_record', seconds: null };
    const start = Object.hasOwn(record, 'start') ? record.start : undefined;
    const end = Object.hasOwn(record, 'end') ? record.end : undefined;
    if (start == null) return { label, reason: 'missing_start', seconds: null };
    if (end == null) return { label, reason: 'missing_end', seconds: null };
    if (!Number.isFinite(start) || !Number.isFinite(end)) {
      return { label, reason: 'invalid_endpoint', seconds: null };
    }
    if (end < start) return { label, reason: 'end_before_start', seconds: null };
    const seconds = end - start;
    if (!Number.isFinite(seconds)) return { label, reason: 'elapsed_overflow', seconds: null };
    if (Number.isInteger(start) && Number.isInteger(end) &&
        ![start, end, seconds].every(Number.isSafeInteger)) {
      return { label, reason: 'unsafe_whole_seconds', seconds: null };
    }
    return { label, reason: 'measured', seconds };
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

test('overflow retains the observed job', () => {
  const byId = new Map(entries);
  byId.set(fourRows[0].id, { start: -Number.MAX_VALUE, end: Number.MAX_VALUE });
  for (const order of [byId, new Map([...byId].reverse())]) {
    const report = syntheticReport(fourRows, order);
    assert.deepStrictEqual(report, {
      rows: [
        { label: 'A', reason: 'elapsed_overflow', seconds: null },
        { label: 'B', reason: 'end_before_start', seconds: null },
        { label: 'C', reason: 'measured', seconds: 0 },
        { label: 'D', reason: 'measured', seconds: 7 }
      ],
      timed: 2, observed: 4
    });
    const serialized = JSON.stringify(report);
    for (const { id } of fourRows) assert.ok(!serialized.includes(id));
  }
});

test('synthetic expected rejection: swapped untimed reasons with 2/4 still timed', () => {
  const report = syntheticReport(fourRows, new Map(entries));
  acceptFour(report);
  const [a, b] = report.rows;
  [a.reason, b.reason] = [b.reason, a.reason];
  assert.throws(() => acceptFour(report), assert.AssertionError);
});

const mixedRoster = [
  ...fourRows,
  { label: 'E', id: 'synthetic-private-echo' },
  { label: 'F', id: 'synthetic-private-foxtrot' },
  { label: 'G', id: 'synthetic-private-golf' },
  { label: 'H', id: 'synthetic-private-hotel' },
  { label: 'I', id: 'synthetic-private-india' },
  { label: 'J', id: 'synthetic-private-juliet' }
];
const extraJob = { label: 'K', id: 'synthetic-private-kilo' };
const mixedEntries = [
  ...entries,
  ['synthetic-private-echo', { end: 12 }],
  ['synthetic-private-foxtrot', { start: 0, end: null }],
  ['synthetic-private-golf', { start: '11', end: 18 }],
  ['synthetic-private-hotel', { start: 15, end: 'unknown' }],
  ['synthetic-private-juliet', null],
  [extraJob.id, { start: 50, end: 55 }]
];

function acceptMixed(report) {
  assert.deepStrictEqual(report, {
    rows: [
      { label: 'A', reason: 'missing_end', seconds: null },
      { label: 'B', reason: 'end_before_start', seconds: null },
      { label: 'C', reason: 'measured', seconds: 0 },
      { label: 'D', reason: 'measured', seconds: 7 },
      { label: 'E', reason: 'missing_start', seconds: null },
      { label: 'F', reason: 'missing_end', seconds: null },
      { label: 'G', reason: 'invalid_endpoint', seconds: null },
      { label: 'H', reason: 'invalid_endpoint', seconds: null },
      { label: 'I', reason: 'missing_record', seconds: null },
      { label: 'J', reason: 'missing_record', seconds: null }
    ],
    timed: 2, observed: 10
  });
  const serialized = JSON.stringify(report);
  for (const { id } of mixedRoster) assert.ok(!serialized.includes(id));
  assert.ok(!serialized.includes(extraJob.id));
}

test('synthetic PASS: missing start, null end and nonnumeric endpoints stay untimed across map orders', () => {
  const shuffled = [9, 4, 2, 6, 0, 8, 3, 7, 1, 5].map(i => mixedEntries[i]);
  for (const order of [mixedEntries, [...mixedEntries].reverse(), shuffled]) {
    acceptMixed(syntheticReport(mixedRoster, new Map(order)));
  }
});

for (const [label, seconds] of [['E', NaN], ['F', 0], ['G', 7], ['H', NaN]]) {
  test(`synthetic expected rejection: invented ${seconds} seconds for ${label} with unchanged counts`, () => {
    const report = syntheticReport(mixedRoster, new Map(mixedEntries));
    acceptMixed(report);
    report.rows.find(row => row.label === label).seconds = seconds;
    assert.throws(() => acceptMixed(report), assert.AssertionError);
  });
}

test('missing interval records retain observed jobs', () => {
  const byId = new Map(mixedEntries);
  assert.equal(byId.has('synthetic-private-india'), false);
  assert.equal(byId.get('synthetic-private-juliet'), null);
  const report = syntheticReport(mixedRoster, byId);
  acceptMixed(report);

  const [extraRow] = syntheticReport([extraJob], byId).rows;
  assert.deepStrictEqual(extraRow, { label: 'K', reason: 'measured', seconds: 5 });
  const substituted = structuredClone(report);
  const missing = substituted.rows.find(row => row.label === 'I');
  missing.label = extraRow.label; // Substitute the extra identity while preserving timing counts.
  assert.throws(() => acceptMixed(substituted), assert.AssertionError);

  Object.assign(missing, extraRow);
  assert.throws(() => acceptMixed(substituted), assert.AssertionError);

  const absentRecord = report.rows.find(row => row.label === 'J');
  const missingEnd = report.rows.find(row => row.label === 'F');
  [absentRecord.reason, missingEnd.reason] = [missingEnd.reason, absentRecord.reason];
  assert.throws(() => acceptMixed(report), assert.AssertionError);
});

function acceptWholeSeconds(report) {
  assert.deepStrictEqual(report, {
    rows: [
      { label: 'A', reason: 'unsafe_whole_seconds', seconds: null },
      { label: 'B', reason: 'unsafe_whole_seconds', seconds: null },
      { label: 'C', reason: 'measured', seconds: 0 },
      { label: 'D', reason: 'measured', seconds: 9007199254740991 }
    ],
    timed: 2, observed: 4
  });
  const serialized = JSON.stringify(report);
  for (const { id } of fourRows) assert.ok(!serialized.includes(id));
}

test('unsafe whole seconds remain observed but untimed', () => {
  const max = Number.MAX_SAFE_INTEGER;
  const records = [
    [fourRows[0].id, { start: -2, end: max }],
    [fourRows[1].id, { start: max + 1, end: max + 2 }], // Both round to 2 ** 53.
    [fourRows[2].id, { start: 35, end: 35 }],
    [fourRows[3].id, { start: 0, end: max }]
  ];
  for (const order of [records, [...records].reverse()]) {
    const report = syntheticReport(fourRows, new Map(order));
    acceptWholeSeconds(report);

    const invented = structuredClone(report);
    Object.assign(invented.rows[1], { reason: 'measured', seconds: 0 });
    invented.timed++;
    assert.throws(() => acceptWholeSeconds(invented), assert.AssertionError);

    const misplaced = structuredClone(report);
    const [a, , c] = misplaced.rows;
    [a.reason, c.reason] = [c.reason, a.reason];
    [a.seconds, c.seconds] = [c.seconds, a.seconds];
    assert.throws(() => acceptWholeSeconds(misplaced), assert.AssertionError);
  }
});

test('inherited interval endpoints cannot certify measured time', () => {
  const records = [
    [fourRows[0].id, Object.assign(Object.create({ start: 11 }), { end: 15 })],
    [fourRows[1].id, Object.assign(Object.create({ end: 24 }), { start: 20 })],
    [fourRows[2].id, { start: 0, end: 0 }],
    [fourRows[3].id, { start: 41, end: 48 }]
  ];
  for (const order of [records, [...records].reverse()]) {
    const report = syntheticReport(fourRows, new Map(order));
    assert.deepStrictEqual(report, {
      rows: [
        { label: 'A', reason: 'missing_start', seconds: null },
        { label: 'B', reason: 'missing_end', seconds: null },
        { label: 'C', reason: 'measured', seconds: 0 },
        { label: 'D', reason: 'measured', seconds: 7 }
      ],
      timed: 2, observed: 4
    });
    const serialized = JSON.stringify(report);
    for (const { id } of fourRows) assert.ok(!serialized.includes(id));
  }
});
