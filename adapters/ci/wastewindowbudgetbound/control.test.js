import test from 'node:test';
import assert from 'node:assert/strict';
import { collect, estimate } from './control.js';

function freeze(value) {
  if (value && typeof value === 'object') {
    Object.values(value).forEach(freeze);
    Object.freeze(value);
  }
  return value;
}

const responses = freeze({
  'runs/window': [
    { items: [{ run: 'alpha', attempt: 1 }], next: 2 },
    { items: [{ run: 'beta', attempt: 3 }], next: null }
  ],
  'runs/older': [{ items: [{ beforeWindow: true }], next: null }],
  'runs/alpha/jobs': [
    { items: ['unit'], next: 2 }, { items: ['build'], next: null }
  ],
  'runs/beta/jobs': [
    { items: ['lint'], next: 2 }, { items: ['check'], next: null }
  ],
  'runs/alpha/attempts/1/jobs': [
    { items: ['build'], next: 2 }, { items: ['unit'], next: null }
  ],
  'runs/beta/attempts/3/jobs': [
    { items: ['check'], next: 2 }, { items: ['lint'], next: null }
  ]
});

const expected = [
  ['runs/window', 1], ['runs/window', 2], ['runs/older', 1],
  ['runs/alpha/jobs', 1], ['runs/alpha/jobs', 2],
  ['runs/alpha/attempts/1/jobs', 1], ['runs/alpha/attempts/1/jobs', 2],
  ['runs/beta/jobs', 1], ['runs/beta/jobs', 2],
  ['runs/beta/attempts/3/jobs', 1], ['runs/beta/attempts/3/jobs', 2]
];
const rows = [
  { run: 'alpha', attempt: 1, job: 'build' }, { run: 'alpha', attempt: 1, job: 'unit' },
  { run: 'beta', attempt: 3, job: 'check' }, { run: 'beta', attempt: 3, job: 'lint' }
];

function replay(allowance, fixture = responses) {
  const calls = [];
  const result = collect((endpoint, page) => {
    calls.push([endpoint, page]);
    return fixture[endpoint]?.[page - 1];
  }, allowance);
  return { result, calls };
}

test('exact-fit covers the old control and every run and attempt roster page', () => {
  assert.equal(estimate, 11);
  const { result, calls } = replay(estimate);
  assert.deepEqual(calls, expected);
  assert.deepEqual(result, { status: 'complete', rows, counts: { 'runs/window': 2, 'runs/older': 1,
      'runs/alpha/jobs': 2, 'runs/beta/jobs': 2,
      'runs/alpha/attempts/1/jobs': 2, 'runs/beta/attempts/3/jobs': 2 } });
});

test('one request short preserves paired rows and withholds the run-only ID', () => {
  const { result, calls } = replay(estimate - 1);
  assert.deepEqual(calls, expected.slice(0, 10));
  assert.deepEqual(result, {
    status: 'incomplete', reason: 'request-budget', endpoint: expected[10][0], page: 2,
    counts: { 'runs/window': 2, 'runs/older': 1,
      'runs/alpha/jobs': 2, 'runs/beta/jobs': 2,
      'runs/alpha/attempts/1/jobs': 2, 'runs/beta/attempts/3/jobs': 1 }, rows: rows.slice(0, 3)
  });
});

test('missing terminal marker leaves the old control unresolved', () => {
  const { result, calls } = replay(11, { ...responses, 'runs/older': [{ items: [] }] });
  assert.equal(result.reason, 'ambiguous-response');
  assert.equal(result.status, 'incomplete');
  assert.deepEqual(calls, expected.slice(0, 3));
});

test('continuation beyond the discovery bound leaves the run set unknown', () => {
  const { result, calls } = replay(11, {
    ...responses, 'runs/window': [responses['runs/window'][0], { items: [], next: 3 }]
  });
  assert.equal(result.status, 'incomplete');
  assert.equal(result.reason, 'page-bound');
  assert.equal(result.page, 3);
  assert.deepEqual(calls, expected.slice(0, 2));
});

test('same-count wrong roster leaves the window incomplete and excludes unmatched IDs', () => {
  const { result, calls } = replay(11, { ...responses, 'runs/beta/attempts/3/jobs': [
    { items: ['check'], next: 2 }, { items: ['Lint'], next: null }
  ] });
  assert.deepEqual(calls, expected);
  assert.equal(result.status, 'incomplete');
  assert.equal(result.reason, 'roster-disagreement');
  assert.deepEqual(result.rows, rows.slice(0, 3));
});
