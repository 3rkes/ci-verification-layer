import assert from 'node:assert/strict';
import test from 'node:test';

// The calendar certifies the scope independently of the observations.
const first = Date.UTC(2026, 3, 1);
const until = Date.UTC(2026, 4, 1);
const day = 24 * 60 * 60 * 1000;
const minute = 60 * 1000;
const calendar = Array.from({length: 30}, (_, i) => first + i * day);

// Each row attests to a UTC day. An empty job list is a positive observation.
// The synthetic collector also supplies adjacent jobs around the window.
function observations() {
  const rows = Array.from({length: 30}, (_, i) => ({
    start: Date.UTC(2026, 3, i + 1), observed: true, jobs: [],
  }));
  rows[0].jobs.push([first - minute, first + minute], [first, first + 3 * minute]);
  rows[29].jobs.push([until - minute, until + 4 * minute], [until, until + minute]);
  return rows;
}

function rollup(scopes, observations) {
  let coverageComplete = scopes.length === calendar.length && observations.length === calendar.length;
  let timingComplete = true;
  let knownMinutes = 0;
  for (const start of calendar) {
    const rows = observations.filter(row => row.start === start);
    if (scopes.filter(scope => scope === start).length !== 1) coverageComplete = false;
    if (rows.length !== 1 || !rows[0].observed) {
      coverageComplete = false;
      continue;
    }
    for (const [jobStart, end] of rows[0].jobs) {
      if (jobStart < start || jobStart >= start + day) continue;
      if (end === null) timingComplete = false;
      else knownMinutes += (end - jobStart) / minute;
    }
  }
  return {knownMinutes, coverageComplete, complete: coverageComplete && timingComplete};
}

test('month uses half-open UTC starts and retains the full cross-midnight duration', () => {
  assert.deepEqual(rollup(calendar, observations()), {
    knownMinutes: 8, coverageComplete: true, complete: true,
  });
});

test('missing and unknown daily observations retain completed days', () => {
  const rows = observations();
  rows[10].observed = false;
  const partial = {knownMinutes: 8, coverageComplete: false, complete: false};
  assert.deepEqual(rollup(calendar, rows), partial);
  rows.splice(10, 1);
  assert.deepEqual(rollup(calendar, rows), partial);
});

test('dropping only an untimed day loses coverage with the same known subtotal', () => {
  const rows = observations();
  rows[12].jobs.push([rows[12].start, null]);
  assert.deepEqual(rollup(calendar, rows), {
    knownMinutes: 8, coverageComplete: true, complete: false,
  });
  rows.splice(12, 1);
  assert.deepEqual(rollup(calendar, rows), {
    knownMinutes: 8, coverageComplete: false, complete: false,
  });
});

test('duplicate certified daily scope alone preserves subtotal and makes coverage partial', () => {
  assert.deepEqual(rollup([...calendar, calendar[29]], observations()), {
    knownMinutes: 8, coverageComplete: false, complete: false,
  });
});

test('explicit verified empty requires a known empty observation for every day', () => {
  const empty = observations().map(row => ({...row, jobs: []}));
  assert.deepEqual(rollup(calendar, empty), {knownMinutes: 0, coverageComplete: true, complete: true});
  assert.deepEqual(rollup(calendar, []), {knownMinutes: 0, coverageComplete: false, complete: false});
});
