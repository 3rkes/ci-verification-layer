'use strict';

const test = require('node:test');
const assert = require('node:assert/strict');
const { decideExit } = require('./index.cjs');

const completeEmpty = Object.freeze({
  roster: 'complete',
  inventory: 'complete',
  projection: 'complete'
});

test('partialEmpty', () => {
  assert.deepEqual(decideExit(completeEmpty), { status: 0, diagnostics: [] });

  const partial = { ...completeEmpty, inventory: 'partial' };
  assert.deepEqual(decideExit(partial), {
    status: 1,
    diagnostics: ['inventory_partial']
  });

  const expected = {
    status: 2,
    diagnostics: ['roster_invalid', 'inventory_partial']
  };
  assert.deepEqual(decideExit({ inventory: 'partial', projection: 'complete' }), expected);
  for (const roster of ['invalid', 'unexpected synthetic value', '', null, undefined, 0, {}, []]) {
    assert.deepEqual(decideExit({ ...partial, roster }), expected);
    assert.deepEqual(decideExit({ projection: 'complete', inventory: 'partial', roster }), expected);
  }

  assert.deepEqual(decideExit({ ...partial, projection: 'invalid' }), {
    status: 2,
    diagnostics: ['inventory_partial', 'projection_invalid']
  });
});

test('all verdict combinations give the same result in every input order', () => {
  const values = ['complete', 'partial', 'invalid'];
  const orders = [[0, 1, 2], [0, 2, 1], [1, 0, 2], [1, 2, 0], [2, 0, 1], [2, 1, 0]];
  for (const roster of values) {
    for (const inventory of values) {
      for (const projection of values) {
        const entries = Object.entries({ roster, inventory, projection });
        const verdicts = [roster, inventory, projection];
        const expected = {
          status: verdicts.includes('invalid') ? 2 : verdicts.includes('partial') ? 1 : 0,
          diagnostics: entries.filter(([, value]) => value !== 'complete')
            .map(([section, value]) => `${section}_${value}`)
        };
        for (const order of orders) {
          const input = Object.fromEntries(order.map(index => entries[index]));
          assert.deepEqual(decideExit(input), expected);
        }
      }
    }
  }
});

test('missing and malformed containers fail closed', () => {
  for (const input of [undefined, null, false, 'complete', [], {}, Object.create(completeEmpty)]) {
    assert.deepEqual(decideExit(input), {
      status: 2,
      diagnostics: ['roster_invalid', 'inventory_invalid', 'projection_invalid']
    });
  }
});

test('unrelated fields are never read', () => {
  const input = {
    ...completeEmpty,
    get records() { throw new Error('unexpected record access'); }
  };
  assert.deepEqual(decideExit(input), { status: 0, diagnostics: [] });
});
