import assert from 'node:assert/strict';
import test from 'node:test';
import { forward, reversed, substituted } from './corpus.js';
import { observe, verdict } from './ledger.js';

test('page and row permutations preserve the roster and observed subtotals', () => {
  const first = observe(forward);
  assert.deepEqual(observe(reversed), first);
  assert.equal(verdict(first), 'match');
  assert.deepEqual([first.roster.size, first.timed, first.untimed, first.observedSeconds],
    [4, 2, 2, 30]);
});

test('foreign untimed substitution fails despite equal counts and observed time', () => {
  const { roster, ...counts } = observe(substituted);
  const original = observe(forward);
  assert.deepEqual(counts, {
    timed: original.timed, untimed: original.untimed, observedSeconds: original.observedSeconds,
  });
  assert.equal(roster.size, original.roster.size);
  assert.equal(verdict({ roster, ...counts }), 'roster-mismatch');
});

test('conflicting timing remains unknown after redelivery in either order', () => {
  for (const pages of [forward, reversed]) {
    assert.equal(observe(pages).roster.get('check'), null);
  }
});
