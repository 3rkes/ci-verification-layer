'use strict';

const test = require('node:test');
const assert = require('node:assert/strict');
const { runPreflight } = require('./preflight');

function request() {
  const window = {
    start: '2024-02-01T00:00:00.000Z',
    end: '2024-03-02T00:00:00.000Z',
    interval: '[start,end)'
  };
  return {
    target: { id: 'fixture-target', ...window },
    control: { id: 'fixture-control', ...window }
  };
}

function fakeHooks(calls) {
  return {
    startStopwatch(...args) { calls.push(['stopwatch', ...args]); },
    collect(...args) { calls.push(['collector', ...args]); return 'fixture result'; }
  };
}

test('exact 30-day scope starts stopwatch then collector with the verified pair', () => {
  const input = request();
  const { start, end } = input.target;
  assert.equal(Date.parse(end) - Date.parse(start), 30 * 86400000);
  const calls = [];
  assert.equal(runPreflight(input, fakeHooks(calls)), 'fixture result');
  assert.deepEqual(calls, [['stopwatch', request()], ['collector', request()]]);
});

const shifted = {
  start: '2024-02-02T00:00:00.000Z',
  end: '2024-03-03T00:00:00.000Z'
};

const invalid = [
  ['shifted 30-day control', q => Object.assign(q.control, shifted)],
  ['matching windows shifted together', q => {
    Object.assign(q.target, shifted);
    Object.assign(q.control, shifted);
  }],
  ['reversed target', q => { [q.target.start, q.target.end] = [q.target.end, q.target.start]; }],
  ['malformed control date', q => { q.control.start = '2024-02-30T00:00:00.000Z'; }],
  ['short interval', q => { q.target.end = '2024-03-01T00:00:00.000Z'; }],
  ['incompatible control precision', q => { q.control.start = '2024-02-01T00:00:00Z'; }],
  ['noncanonical UTC offset', q => { q.target.end = '2024-03-02T00:00:00.000+00:00'; }],
  ['inclusive end', q => { q.control.interval = '[start,end]'; }],
  ['swapped identities', q => { [q.target.id, q.control.id] = [q.control.id, q.target.id]; }],
  ['control aliases target', q => { q.control = q.target; }],
  ['unknown target', q => { q.target.id = 'fixture-other'; }],
  ['missing target', q => { delete q.target; }],
  ['missing control', q => { delete q.control; }],
  ['missing control endpoint', q => { delete q.control.end; }]
];

for (const [name, change] of invalid) {
  test(name + ' stops before stopwatch and collector', () => {
    const input = request();
    change(input);
    const calls = [];
    assert.throws(() => runPreflight(input, fakeHooks(calls)), RangeError);
    assert.deepEqual(calls, []);
  });
}
