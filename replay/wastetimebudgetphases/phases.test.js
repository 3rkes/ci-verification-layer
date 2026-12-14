import assert from 'node:assert/strict';
import { readFileSync } from 'node:fs';
import test from 'node:test';
import { replay } from '../replay.js';

const history = JSON.parse(readFileSync(new URL('./history.json', import.meta.url)));
const required = ['json', 'markdown'];
const previous = [
  { invocation: 'old', output: 'json', phase: 'committed', tick: 40 },
  { invocation: 'old', output: 'markdown', phase: 'committed', tick: 50 },
];
const first = { invocation: 'new', output: 'json', phase: 'committed', tick: 800 };
const second = { invocation: 'new', output: 'markdown', phase: 'committed', tick: 999 };
// Absolute synthetic ticks in seconds. The invocation begins at 100.
const clock = { start: 100, deadline: 1000 };
function audit(now, receipts) {
  const run = replay(history);
  const committed = required.filter(output => receipts.some(receipt =>
    receipt.output === output && receipt.invocation === 'new' &&
    receipt.phase === 'committed' && receipt.tick >= clock.start &&
    receipt.tick <= now && receipt.tick < clock.deadline));
  return {
    status: now < clock.deadline && committed.length === required.length ? 'complete' : 'incomplete',
    committed,
    misses: run.after.misses,
  };
}

const miss = {
  pr: 'synthetic-pr', run_id: 'synthetic-suite', observation_id: 'example-1',
  test_id: 'example', flaky: false,
};
function check(now, receipts, status, committed) {
  assert.deepEqual(audit(now, [...previous, ...receipts]), { status, committed, misses: [miss] });
}

test('both new durable outputs before the deadline complete the synthetic report', () => {
  check(999, [first, second], 'complete', ['json', 'markdown']);
});

test('at the deadline one new output and a valid old pair remain incomplete', () => {
  check(1000, [first], 'incomplete', ['json']);
});

test('same receipt count and clock with a previous invocation cannot supply the second output', () => {
  check(999, [first, { ...second, invocation: 'old' }], 'incomplete', ['json']);
});

test('same receipt count and clock with a staged second output remain incomplete', () => {
  check(999, [first, { ...second, phase: 'staged' }], 'incomplete', ['json']);
});

test('same receipt count and clock with duplicate output remain incomplete', () => {
  check(999, [first, { ...second, output: 'json' }], 'incomplete', ['json']);
});

test('a commit exactly at the deadline is outside the budget', () => {
  check(1000, [first, { ...second, tick: 1000 }], 'incomplete', ['json']);
});
