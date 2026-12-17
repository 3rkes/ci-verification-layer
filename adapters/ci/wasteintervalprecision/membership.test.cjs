const test = require('node:test');
const assert = require('node:assert/strict');
const { summarize } = require('./membership.cjs');

const roster = ['a', 'b', 'c', 'd'];
const rows = [
  { id: 'a', start: '2026-04-01T12:34:55Z', precision: 'second', seconds: 2 },
  { id: 'b', start: '2026-04-01T12:34:56Z', precision: 'second', seconds: 3 },
  { id: 'c', start: '2026-05-01T12:34:55Z', precision: 'second', seconds: 5 },
  { id: 'd', start: '2026-05-01T12:34:56Z', precision: 'second', seconds: 7 },
];

test('precise control includes the lower instant and excludes the upper instant', () => {
  assert.deepEqual(summarize(roster, [...rows, rows[1], { ...rows[1], id: 'x' }]), {
    inside: ['b', 'c'], outside: ['a', 'd'], unresolved: [], knownSeconds: 8, rosterComplete: true,
  });
});

for (const [index, boundary] of [[1, 'lower'], [2, 'upper']]) {
  test(boundary + ' boundary date leaves that candidate unresolved', () => {
    const page = rows.map((row, i) => i === index
      ? { ...row, start: row.start.slice(0, 10), precision: 'day' } : row);
    assert.deepEqual(summarize(roster, page), {
      inside: [index === 1 ? 'c' : 'b'], outside: ['a', 'd'], unresolved: [roster[index]],
      knownSeconds: index === 1 ? 5 : 3, rosterComplete: false,
    });
  });
}

for (const [reason, replacement] of [
  ['missing candidate', []],
  ['missing start', [{ ...rows[1], start: undefined }]],
  ['invalid calendar day', [{ ...rows[1], start: '2026-04-31T12:34:56Z' }]],
  ['date marked precise', [{ ...rows[1], start: '2026-04-01' }]],
  ['timestamp marked coarse', [{ ...rows[1], precision: 'day' }]],
  ['interior date only', [{ ...rows[1], start: '2026-04-15', precision: 'day' }]],
  ['same-ID disagreement', [rows[1], { ...rows[1], start: rows[0].start }]],
]) {
  test(reason + ' retains independent exact observations', () => {
    assert.deepEqual(summarize(roster, [rows[0], ...replacement, ...rows.slice(2)]), {
      inside: ['c'], outside: ['a', 'd'], unresolved: ['b'], knownSeconds: 5, rosterComplete: false,
    });
  });
}

test('unidentified observations and duplicates preserve partial roster coverage across page orders', () => {
  const { start, precision, seconds } = rows[1];
  const anonymous = { start, precision, seconds };
  const page = [null, rows[0], rows[2], anonymous, { ...rows[2] }, rows[3]];
  for (const observations of [page, [...page].reverse(), [...page.slice(3), ...page.slice(0, 3)]]) {
    assert.deepEqual(summarize(roster, observations), {
      inside: ['c'], outside: ['a', 'd'], unresolved: ['b'], knownSeconds: 5, rosterComplete: false,
    });
  }
});
