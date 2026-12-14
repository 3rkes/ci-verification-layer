const assert = require('node:assert/strict');
const test = require('node:test');

const day = 24 * 60 * 60;

// Closed intervals of synthetic UTC seconds. Both milestones use the same
// causal change as their origin. Reversed chronology is unusable evidence.
function valid(interval) {
  return Array.isArray(interval) && interval.length === 2 &&
    Number.isSafeInteger(interval[0]) && Number.isSafeInteger(interval[1]) &&
    interval[0] <= interval[1];
}

function latency(change, milestone) {
  if (!valid(change) || !valid(milestone) || milestone[0] < change[1]) {
    return 'unknown';
  }
  const minimum = milestone[0] - change[1];
  const maximum = milestone[1] - change[0];
  if (maximum <= day) return 'within';
  if (minimum > day) return 'late';
  return 'uncertain';
}

// Each input is one already-confirmed skipped failure. Notification and
// delivery clocks describe separate events and never substitute for a milestone.
function assess(misses) {
  return misses.map(({ id, change, observed, attributed }) => ({
    id,
    observation: latency(change, observed),
    attribution: latency(change, attributed),
  }));
}

const change = [100, 110];
const cases = [
  ['exactly 24 hours at the upper bound', [day + 90, day + 100], 'within'],
  ['one second over at the lower bound', [day + 111, day + 120], 'late'],
  ['exactly 24 hours at the lower bound', [day + 110, day + 111], 'uncertain'],
  ['origin uncertainty straddles the limit', [day + 105, day + 105], 'uncertain'],
  ['milestone uncertainty straddles the limit', [day + 90, day + 120], 'uncertain'],
  ['missing milestone', undefined, 'unknown'],
  ['missing upper endpoint', [day], 'unknown'],
  ['missing lower endpoint', [null, day], 'unknown'],
  ['reversed milestone bounds', [150, 140], 'unknown'],
  ['milestone predates change', [80, 90], 'unknown'],
];

for (const [name, milestone, expected] of cases) {
  test(name, () => {
    assert.equal(latency(change, milestone), expected);
  });
}

test('incomplete clocks preserve each confirmed miss and independent milestone', () => {
  const misses = [
    { id: 'A', change, observed: [120, 122], attributed: [day + 111, day + 120] },
    { id: 'B', change, observed: [day + 105, day + 105] },
    { id: 'C', change, attributed: [130, 140] },
    { id: 'D', change: [110, 100], observed: [120, 130], attributed: [140, 150] },
    { id: 'E', observed: [120, 130], attributed: [140, 150] },
  ];
  const expected = [
    { id: 'A', observation: 'within', attribution: 'late' },
    { id: 'B', observation: 'uncertain', attribution: 'unknown' },
    { id: 'C', observation: 'unknown', attribution: 'within' },
    { id: 'D', observation: 'unknown', attribution: 'unknown' },
    { id: 'E', observation: 'unknown', attribution: 'unknown' },
  ];
  assert.deepEqual(assess(misses), expected);
  for (const clock of [[200, 201], [2 * day, 3 * day]]) {
    const notified = misses.map(miss => ({ ...miss, notified: clock, delivered: clock }));
    assert.deepEqual(assess(notified), expected);
  }
});
