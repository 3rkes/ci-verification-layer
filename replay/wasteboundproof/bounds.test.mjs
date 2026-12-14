// Offline evidence for #589. Run from the repository root with
// npm_config_offline=true bash .github/scripts/run-area-tests.sh replay
// The Shadow workflow uses the same replay package and node --test discovery.
// Both captures describe the same synthetic repository and complete row inventory.
// Subtract the signed offset to convert the local clock to UTC.
// 02:00 +02:00 = 00:00Z on both dates. In [Nov 1, Dec 1), B and C belong.
// Changing only the lower offset to +01:00 moves the start to 01:00Z: only C belongs.
// Changing only the upper offset to +01:00 moves the end to 01:00Z: B, C and D belong.
// Reject either mismatched pair before counting. A rejected count is unknown.
// This checks membership and compatibility only. Real inventory and timing remain unverified.
import assert from 'node:assert/strict';
import test from 'node:test';

const reference = ['2026-11-01T00:00:00Z', '2026-12-01T00:00:00Z'];
const equivalent = ['2026-11-01T02:00:00+02:00', '2026-12-01T02:00:00+02:00'];
const starts = [
  ['A', '2026-10-31T23:59:59.999Z'],
  ['B', '2026-11-01T00:00:00Z'],
  ['C', '2026-11-30T23:59:59.999Z'],
  ['D', '2026-12-01T00:00:00Z'],
];

function members(bounds, rows) {
  const [lower, upper] = bounds.map(Date.parse);
  return rows.filter(([, time]) => {
    const instant = Date.parse(time);
    return lower <= instant && instant < upper;
  }).map(([id]) => id);
}

function pairedCount(first, second, rows) {
  if (!first.every((time, i) => Date.parse(time) === Date.parse(second[i]))) return null;
  return members(first, rows).length;
}

test('equivalent capture instants include B and C and preserve verified zero', () => {
  assert.deepEqual(members(reference, starts), ['B', 'C']);
  assert.deepEqual(members(equivalent, starts), ['B', 'C']);
  assert.equal(pairedCount(reference, equivalent, starts), 2);
  assert.equal(pairedCount(reference, equivalent, []), 0);
});

test('same displayed dates with a shifted lower or upper instant reject the pair', () => {
  const laterStart = ['2026-11-01T02:00:00+01:00', equivalent[1]];
  const laterEnd = [equivalent[0], '2026-12-01T02:00:00+01:00'];
  assert.deepEqual(members(laterStart, starts), ['C']);
  assert.deepEqual(members(laterEnd, starts), ['B', 'C', 'D']);
  for (const shifted of [laterStart, laterEnd]) {
    assert.equal(pairedCount(equivalent, shifted, starts), null);
    assert.equal(pairedCount(equivalent, shifted, []), null);
  }
});
