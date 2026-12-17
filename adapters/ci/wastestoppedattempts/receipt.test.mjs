import test from 'node:test';
import assert from 'node:assert/strict';
import { begin, review, stream } from './receipt.mjs';

const a = 'fixture-a';
const b = 'fixture-b';
const expected = (reason, verified = [], complete = false) => ({ reason, verified, complete });

test('current independent terminal streams verify the complete roster', () => {
  const now = begin();
  assert.deepEqual(review(now, stream(now, [a, b], 'terminal'), stream(now, [a, b], 'terminal')), expected('complete', [a, b], true));
});

test('interruption records only the common verified prefix, even when both prefixes agree', () => {
  const now = begin();
  const stopped = stream(now, [a]);
  for (const other of [stream(now, [a]), stream(now, [a, b], 'terminal')]) {
    assert.deepEqual(review(now, stopped, other), expected('interrupted', [a]));
    assert.deepEqual(review(now, other, stopped), expected('interrupted', [a]));
  }
  assert.deepEqual(review(now, stream(now, []), stopped), expected('interrupted'));
});

test('a new invocation rejects the old incomplete pair, either stale half, and the prior receipt', () => {
  const old = begin();
  const now = begin();
  const capture = stream(old, [a]);
  const recount = stream(old, [a]);
  const partial = review(old, capture, recount);
  const fresh = stream(now, [a], 'terminal');
  for (const pair of [[capture, recount], [capture, fresh], [fresh, recount], [partial, fresh]]) {
    assert.deepEqual(review(now, ...pair), expected('context_mismatch'));
  }
});

test('scope must match the current request on both halves, even if they agree with each other', () => {
  const now = begin();
  const good = stream(now, [a], 'terminal');
  const wrong = { ...good, scope: 'fixture-window-b' };
  for (const pair of [[wrong, good], [good, wrong], [wrong, wrong]]) {
    assert.deepEqual(review(now, ...pair), expected('scope_mismatch'));
  }
});

test('a tail alone cannot resume an earlier partial receipt', () => {
  const old = begin();
  assert.deepEqual(review(old, stream(old, [a]), stream(old, [a])), expected('interrupted', [a]));
  const now = begin();
  assert.deepEqual(review(now, stream(now, [b], 'terminal'), stream(now, [b], 'terminal')), expected('capture_mismatch'));
});

test('mismatched observation or terminal length preserves only verified observations', () => {
  const now = begin();
  const good = stream(now, [a, b], 'terminal');
  for (const other of [stream(now, [a, a], 'terminal'), stream(now, [a], 'terminal')]) {
    assert.deepEqual(review(now, good, other), expected('capture_mismatch', [a]));
  }
});

test('oversized, malformed and ambiguous streams fail closed with a fixed reason', () => {
  const now = begin();
  const good = stream(now, [a]);
  for (const other of [stream(now, [a, b, b]), stream(now, null), stream(now, [a], '?')]) {
    assert.deepEqual(review(now, other, good), expected('invalid_stream'));
  }
});

test('two short terminal trails cannot contradict the known fixture roster', () => {
  const now = begin();
  const short = stream(now, [a], 'terminal');
  assert.deepEqual(review(now, short, short), expected('capture_mismatch', [a]));
  const empty = stream(now, [], 'terminal');
  assert.deepEqual(review(now, empty, empty), expected('capture_mismatch'));
});
