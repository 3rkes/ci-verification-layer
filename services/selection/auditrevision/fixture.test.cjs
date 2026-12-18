'use strict';

const test = require('node:test');
const assert = require('node:assert/strict');
const { classify } = require('./classify.cjs');

test('mixedRevision', () => {
  assert.deepEqual(classify('agent', ['human']), {
    originalAuthor: 'agent', revision: 'human',
  });
  assert.deepEqual(classify('human', ['agent']), {
    originalAuthor: 'human', revision: 'agent',
  });
  assert.deepEqual(classify('human'), {
    originalAuthor: 'human', revision: 'unknown',
  });
  assert.deepEqual(classify('agent', ['human', 'agent']), {
    originalAuthor: 'agent', revision: 'mixed',
  });
});

test('revision evidence never fills in unknown authorship', () => {
  assert.deepEqual(classify('unknown', ['agent', 'unknown', 'agent']), {
    originalAuthor: 'unknown', revision: 'agent',
  });
  assert.deepEqual(classify('unknown', ['unknown']), {
    originalAuthor: 'unknown', revision: 'unknown',
  });
});
