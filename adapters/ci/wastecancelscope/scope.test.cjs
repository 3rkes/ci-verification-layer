const test = require('node:test');
const assert = require('node:assert/strict');
const { evaluate } = require('./scope.cjs');

const first = Date.parse('2026-01-01T00:00:00Z');
const last = Date.parse('2026-01-02T00:00:00Z');
const job = (id, start, end = null, neverStarted = false) => ({ id, start, end, neverStarted });
const obs = (id, state = 'canceled') => ({ id, state });

function check(roster, observations, expected, complete) {
  const result = evaluate(roster, observations);
  assert.deepEqual(result.rows, new Map(expected));
  assert.equal(result.complete, complete);
  assert.equal(result.startedDenominator, complete ? expected.length : null);
}

test('Integration counts canceled starts and excludes confirmed never-started jobs', () => {
  const roster = [job('A', first, first + 5), job('B', first), job('C', null, null, true)];
  check(roster, [obs('A'), obs('B'), obs('C', 'never-started')], [['A', 5], ['B', null]], true);
  check([roster[2]], [obs('C', 'never-started')], [], true);
});

test('Integration preserves the half-open UTC start window and full known duration', () => {
  const roster = [job('a', first - 1, first), job('b', first, first),
    job('c', last - 1, last + 1), job('d', last)];
  check(roster, roster.map(({ id }) => obs(id)), [['b', 0], ['c', 2]], true);
});

test('Integration accepts exact redelivery and quarantines contradictory deliveries in either order', () => {
  const roster = [job('A', first), job('B', first, first + 8)];
  check(roster, [obs('A'), obs('A'), obs('B')], [['A', null], ['B', 8]], true);
  for (const pair of [[obs('A'), obs('A', 'never-started')], [obs('A', 'never-started'), obs('A')]]) {
    check(roster, [...pair, obs('B')], [['B', 8]], false);
  }
});

test('Integration retains verified rows while ambiguous or mismatched evidence prevents exact totals', () => {
  for (const [row, observation] of [
    [job('B', null), obs('B')],
    [job('B', null), obs('B', 'never-started')],
    [job('B', first), obs('B', 'never-started')],
    [job('B', null, null, true), obs('B')],
    [job('B', first), obs('B', 'unknown')],
    [job('B', first), obs('b')],
    [job('B', first), null],
  ]) {
    check([job('A', first), row], observation ? [obs('A'), observation] : [obs('A')], [['A', null]], false);
  }
  check([job('A', first)], [obs('A'), obs('foreign')], [['A', null]], false);
  check([job('B', first), job('B', first + 1)], [obs('B')], [], false);
  check([job('B', first, first - 1)], [obs('B')], [['B', null]], false);
});

test('Integration distinguishes a verified empty roster from missing or malformed receipts', () => {
  check([], [], [], true);
  for (const receipt of [null, undefined, {}, '', 0]) {
    check(receipt, [], [], false);
    check([], receipt, [], false);
  }
  check(undefined, undefined, [], false);
});

test('Integration preserves an independently verified start alongside malformed rows', () => {
  const valid = job('A', first, first + 7);
  for (const malformed of [null, undefined, false, 1, 'A', [], {}, { id: '' }, { id: 7 }, { id: 'B' }]) {
    check([valid, malformed], [obs('A')], [['A', 7]], false);
    check([valid], [malformed, obs('A')], [['A', 7]], false);
  }
  check([valid, job('B', last, 'bad')], [obs('A'), obs('B')], [['A', 7]], false);
  check([, valid], [obs('A')], [['A', 7]], false);
  check([valid], [obs('A'), ,], [['A', 7]], false);
  check([valid, { id: 'A' }], [obs('A')], [], false);
  check([valid], [obs('A'), { id: 'A' }], [], false);
  check([{ id: 'A', start: first, neverStarted: false }], [obs('A')], [], false);
});
