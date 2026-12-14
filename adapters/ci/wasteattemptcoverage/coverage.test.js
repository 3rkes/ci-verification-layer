import test from 'node:test';
import assert from 'node:assert/strict';
import { fixturePage, walk } from './coverage.js';

test('original consumes the last request and retry evidence stays missing', () => {
  const calls = [];
  const result = walk(2, (attempt, page) => {
    calls.push([attempt, page]);
    return fixturePage(attempt, page);
  });
  assert.deepEqual(calls, [['original', 'first'], ['original', 'second']]);
  assert.deepEqual(result.requests, calls.map(([attempt, page]) => ({ attempt, page })));
  assert.equal(result.remaining, 0);
  assert.deepEqual(result.attempts.original, {
    coverage: 'complete', observedWork: 8, confirmedPages: ['first', 'second'],
  });
  assert.deepEqual(result.attempts.retry, {
    coverage: 'missing', observedWork: null, confirmedPages: [],
  });
  assert.equal(result.coverage, 'unknown');
  assert.equal(result.totalWork, null);
  assert.equal(result.observedWork, 8);
});

test('both exact page chains terminate and certify the full control', () => {
  const result = walk(3);
  assert.deepEqual(result.requests, [
    { attempt: 'original', page: 'first' }, { attempt: 'original', page: 'second' },
    { attempt: 'retry', page: 'first' },
  ]);
  assert.equal(result.remaining, 0);
  assert.deepEqual(result.attempts.retry, {
    coverage: 'complete', observedWork: 2, confirmedPages: ['first'],
  });
  assert.equal(result.coverage, 'complete');
  assert.equal(result.totalWork, 10);
});

test('early exhaustion cannot certify a partial original page chain', () => {
  const result = walk(3, (attempt, page) => ({ ...fixturePage(attempt, page), next: null }));
  assert.equal(result.attempts.original.coverage, 'partial');
  assert.deepEqual(result.attempts.original.confirmedPages, ['first']);
  assert.equal(result.coverage, 'unknown');
  assert.equal(result.totalWork, null);
});

test('absent or fake terminal markers cannot certify the retry', () => {
  for (const next of [undefined, false, '', 'done', 'first']) {
    const result = walk(3, (attempt, page) => {
      const record = fixturePage(attempt, page);
      return attempt === 'retry' ? { ...record, next } : record;
    });
    assert.equal(result.attempts.retry.coverage, 'partial');
    assert.equal(result.totalWork, null);
  }
});

test('terminal evidence from the wrong attempt or page cannot substitute for retry', () => {
  for (const replacement of [{ attempt: 'original' }, { page: 'second' }]) {
    const result = walk(3, (attempt, page) => {
      const record = fixturePage(attempt, page);
      return attempt === 'retry' ? { ...record, ...replacement } : record;
    });
    assert.deepEqual(result.attempts.retry.confirmedPages, []);
    assert.equal(result.observedWork, 8);
    assert.equal(result.coverage, 'unknown');
  }
});
