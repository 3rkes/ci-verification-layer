'use strict';

const test = require('node:test');
const assert = require('node:assert/strict');
const { assembleFixtureBatch } = require('./fixture-batch.cjs');

const a = { id: 'sample-a' };
const c = { id: 'sample-c' };
const unavailable = { state: 'unavailable', records: [], missingKeys: [] };

function readerSpy(rows) {
  const calls = [];
  function read(key) {
    calls.push(key);
    return rows.get(key);
  }
  return { calls, read };
}

test('live, absent and unrecognized modes make zero reads', () => {
  const { calls, read } = readerSpy(new Map());
  for (const mode of ['live', undefined, null, 'unknown', 'Fixture', ['fixture']]) {
    assert.deepEqual(assembleFixtureBatch(mode, read, ['A']), unavailable);
  }
  assert.deepEqual(calls, []);
});

test('empty requests make zero reads and yield no evidence', () => {
  const { calls, read } = readerSpy(new Map());
  assert.deepEqual(assembleFixtureBatch('fixture', read, []), unavailable);
  assert.deepEqual(calls, []);
});

test('A B A C reads A B C once and keeps A and C when B is missing', () => {
  const { calls, read } = readerSpy(new Map([['A', a], ['C', c]]));
  assert.deepEqual(assembleFixtureBatch('fixture', read, ['A', 'B', 'A', 'C']), {
    state: 'partial', records: [a, c], missingKeys: ['B'],
  });
  assert.deepEqual(calls, ['A', 'B', 'C']);
});

test('complete batches preserve first-seen opaque key order', () => {
  const { calls, read } = readerSpy(new Map([['A', a], [' A', c]]));
  assert.deepEqual(assembleFixtureBatch('fixture', read, [' A', 'A', ' A']), {
    state: 'complete', records: [c, a], missingKeys: [],
  });
  assert.deepEqual(calls, [' A', 'A']);
});

test('all-missing batches list each missing key once', () => {
  const { calls, read } = readerSpy(new Map([['B', null]]));
  assert.deepEqual(assembleFixtureBatch('fixture', read, ['B', 'A', 'B']), {
    state: 'partial', records: [], missingKeys: ['B', 'A'],
  });
  assert.deepEqual(calls, ['B', 'A']);
});

test('a thrown read stops immediately and discards prior records and misses', () => {
  const calls = [];
  function read(key) {
    calls.push(key);
    if (key === 'C') throw new Error('synthetic failure');
    return key === 'A' ? a : undefined;
  }
  assert.deepEqual(assembleFixtureBatch('fixture', read, ['A', 'B', 'C', 'D']), unavailable);
  assert.deepEqual(calls, ['A', 'B', 'C']);
});
