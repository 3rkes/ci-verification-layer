import assert from 'node:assert/strict';
import test from 'node:test';
import { compareClock, phases, verifyOutputs } from './fixture.js';

const target = { scope: 'fixture/repo', invocation: 'sample-1' };
const receipts = {
  text: 'Synthetic waste report\nScope: fixture/repo\nInvocation: sample-1\n',
  json: { report: 'synthetic-waste', scope: 'fixture/repo', invocation: 'sample-1' },
};
const ticks = { start: 10, reportReady: 20, textReceived: 30, jsonReceived: 40 };

function unknown(samples, phase) {
  assert.deepEqual(compareClock(samples), {
    kind: 'synthetic-clock', comparison: 'unknown', phase, realTiming: 'unassessed',
  });
  assert.deepEqual(verifyOutputs(target, receipts), { kind: 'fixture-outputs', complete: true });
}

for (const phase of phases) {
  test(`unavailable ${phase} with valid fixture outputs`, () => {
    unknown({ ...ticks, [phase]: null }, phase);
    const missing = { ...ticks };
    delete missing[phase];
    unknown(missing, phase);
  });
}

for (const [phase, reversed] of [['reportReady', 9], ['textReceived', 19], ['jsonReceived', 29]]) {
  test(`backwards at ${phase} with positive endpoint difference`, () => {
    unknown({ ...ticks, [phase]: reversed }, phase);
  });
}

for (const [seconds, comparison] of [[30, 'under-900s'], [899, 'under-900s'], [900, 'at-or-over-900s']]) {
  test(`monotonic synthetic ${seconds}s compares as ${comparison}`, () => {
    assert.deepEqual(compareClock({ ...ticks, jsonReceived: ticks.start + seconds }), {
      kind: 'synthetic-clock', comparison, realTiming: 'unassessed',
    });
  });
}

test('both fixture outputs must match the requested scope and invocation', () => {
  for (const key of ['scope', 'invocation']) {
    assert.equal(verifyOutputs(target, { ...receipts,
      text: receipts.text.replace(target[key], 'different'),
    }).complete, false);
    assert.equal(verifyOutputs(target, { ...receipts,
      json: { ...receipts.json, [key]: 'different' },
    }).complete, false);
  }
  for (const format of ['text', 'json']) {
    assert.equal(verifyOutputs(target, { ...receipts, [format]: null }).complete, false);
  }
});
