'use strict';

const test = require('node:test');
const assert = require('node:assert/strict');
const { countAttempts } = require('./index.cjs');

test('operatorRerun', () => {
  const attempts = [
    { authorClass: 'agent', initiatorClass: 'agent' },
    { authorClass: 'agent', initiatorClass: 'human' },
    { authorClass: 'agent', initiatorClass: 'human' },
    { authorClass: 'human' },
  ];
  for (const order of [attempts, attempts.toReversed()]) {
    const table = countAttempts(order);
    assert.deepEqual(table, {
      agent: { agent: 1, human: 2, unknown: 0 },
      human: { agent: 0, human: 0, unknown: 1 },
      unknown: { agent: 0, human: 0, unknown: 0 },
    });
    const cells = Object.values(table).flatMap(Object.values);
    assert.equal(cells.reduce((sum, count) => sum + count, 0), 4);
  }
});

test('unknown classes retain the known side of each attempt', () => {
  const table = countAttempts([
    { authorClass: 'unknown', initiatorClass: 'human' },
    { authorClass: 'agent', initiatorClass: 'unknown' },
    { authorClass: 'agent', initiatorClass: null },
  ]);
  assert.equal(table.unknown.human, 1);
  assert.equal(table.agent.unknown, 2);
});
