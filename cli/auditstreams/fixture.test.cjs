'use strict';

const test = require('node:test');
const assert = require('node:assert/strict');
const { route } = require('./index.cjs');

test('isolatedSinks', () => {
  const payload = '  sample\r\nnext\n';
  const sentinel = 'PRIVATE_SENTINEL';
  const ready = { kind: 'ready', payload, warnings: ['PARTIAL', 'EMPTY', 'PARTIAL'] };

  function check(outcome, expected, throwAt = 0) {
    const trace = [];
    function record(channel, value) {
      trace.push([channel, value]);
      if (trace.length === throwAt) throw new Error(sentinel);
    }
    const status = route(outcome, {
      out: value => record('out', value),
      err: value => record('err', value)
    });
    assert.equal(status, throwAt ? 'WRITE_FAILED' : 'SENT');
    assert.deepEqual(trace, expected);
    assert.equal(JSON.stringify([status, trace]).includes(sentinel), false);
  }

  const success = [
    ['out', payload],
    ['err', 'PARTIAL\n'],
    ['err', 'EMPTY\n'],
    ['err', 'PARTIAL\n']
  ];
  check(ready, success);
  check({ ...ready, warnings: [] }, [['out', payload]]);
  check({ kind: 'failed', payload: sentinel, warnings: ['EMPTY'] }, [['err', 'FAILED\n']]);

  for (const invalid of [
    { ...ready, payload: sentinel, warnings: ['PARTIAL', 'EMPTY', 'UNKNOWN'] },
    { ...ready, warnings: ['EMPTY', , 'PARTIAL'] },
    { ...ready, warnings: 'EMPTY' },
    { kind: 'ready', payload },
    { ...ready, payload: '' },
    { ...ready, payload: 1 },
    { kind: 'unknown', payload: sentinel },
    null,
    undefined
  ]) {
    check(invalid, [['err', 'INVALID\n']]);
  }

  check(ready, success.slice(0, 1), 1);
  check(ready, success.slice(0, 2), 2);
  check(ready, success.slice(0, 3), 3);
  check({ kind: 'failed', payload: sentinel }, [['err', 'FAILED\n']], 1);
  check(null, [['err', 'INVALID\n']], 1);
});
