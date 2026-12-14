'use strict';
const test = require('node:test');
const assert = require('node:assert/strict');
const { bindCapture } = require('.');

const request = { repositoryId: '101', alias: 'demo', start: '2026-02-01T00:00:00Z',
  end: '2026-02-02T00:00:00Z', invocationHash: 'hash-a', captureId: 'capture-a' };
const capture = { repositoryId: '101', alias: 'demo', start: '2026-02-01T00:00:00.000Z',
  end: '2026-02-02T00:00:00Z', invocationHash: 'hash-a', captureId: 'capture-a',
  verified: true, report: { state: 'partial', observed: 3, missing: 1 } };

test('matched partial evidence', () => {
  assert.deepEqual(bindCapture(request, capture),
    { report: { state: 'partial', observed: 3, missing: 1 }, reason: null });
});
test('verified zero result', () => {
  assert.deepEqual(bindCapture(request, { ...capture, report: 0 }), { report: 0, reason: null });
});
for (const [name, requested, received, reason] of [
  ['missing shared identity', { repositoryId: undefined }, { repositoryId: undefined }, 'missing_repository_id'],
  ['same alias on another repository', {}, { repositoryId: '102' }, 'repository_mismatch'],
  ['next window', {}, { start: '2026-02-02T00:00:00Z', end: '2026-02-03T00:00:00Z' }, 'window_mismatch'],
  ['end differs by one millisecond', {}, { end: '2026-02-02T00:00:00.001Z' }, 'window_mismatch'],
  ['empty interval', { end: request.start }, { end: capture.start }, 'window_mismatch'],
  ['impossible UTC date', { end: '2026-02-30T00:00:00Z' }, { end: '2026-02-30T00:00:00Z' }, 'window_mismatch'],
  ['wrong invocation hash', {}, { invocationHash: 'hash-b' }, 'invocation_mismatch'],
  ['older capture for same invocation', {}, { captureId: 'capture-previous' }, 'capture_mismatch'],
  ['missing capture binding', { captureId: undefined }, { captureId: undefined }, 'capture_mismatch'],
  ['unverified capture', {}, { verified: false }, 'unverified_capture']
]) {
  test(name, () => {
    assert.deepEqual(bindCapture({ ...request, ...requested }, { ...capture, ...received }),
      { report: null, reason });
  });
}
