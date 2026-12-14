'use strict';
const test = require('node:test');
const assert = require('node:assert/strict');
const { bindCapture } = require('.');

const request = { repositoryId: '101', alias: 'demo', start: '2026-02-01T00:00:00Z',
  end: '2026-02-02T00:00:00Z', invocationHash: 'hash-a', captureId: 'capture-a' };
const capture = { repositoryId: '101', alias: 'demo', start: '2026-02-01T00:00:00.000Z',
  end: '2026-02-02T00:00:00Z', invocationHash: 'hash-a', captureId: 'capture-a',
  report: '{"state":"partial","observed":3,"missing":1}' };
// Independent fixture values, recorded outside the capture.
const proof = { repositoryId: '101', start: '2026-02-01T00:00:00Z',
  end: '2026-02-02T00:00:00Z', invocationHash: 'hash-a', captureId: 'capture-a',
  sha256: '04272cb2e540bd64f43baa92bf1d93c2fdf0db3814d0db97f8169ffa4317537a' };

test('matched partial evidence', () => {
  assert.deepEqual(bindCapture(request, capture, proof),
    { report: { state: 'partial', observed: 3, missing: 1 }, reason: null });
});
test('verified zero result', () => {
  assert.deepEqual(bindCapture(request, { ...capture, report: '0' },
    { ...proof, sha256: '5feceb66ffc86f38d952786c6d696c79c2dbc239dd4e91b46729d73a27fb57e9' }), { report: 0, reason: null });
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
  ['missing report', {}, { report: undefined }, 'unverified_capture']
]) {
  test(name, () => {
    assert.deepEqual(bindCapture({ ...request, ...requested }, { ...capture, ...received }, proof),
      { report: null, reason });
  });
}

for (const [name, received, trusted] of [
  ['self-attested report without independent proof', capture, undefined],
  ['self-attested swapped report', { ...capture, report: '0' }, proof],
  ['self-attested swapped report with same subtotal',
    { ...capture, report: '{"state":"complete","observed":3,"missing":0}' }, proof],
  ['proof for another repository with same alias', capture, { ...proof, repositoryId: '102', alias: 'demo' }],
  ['proof without immutable repository identity', capture, { ...proof, repositoryId: undefined, alias: 'demo' }],
  ['proof with different start', capture, { ...proof, start: '2026-01-31T00:00:00Z' }],
  ['proof with different end', capture, { ...proof, end: '2026-02-03T00:00:00Z' }],
  ['proof for another invocation', capture, { ...proof, invocationHash: 'hash-b' }],
  ['proof for another capture', capture, { ...proof, captureId: 'capture-previous' }],
  ['byte difference with equivalent JSON', { ...capture, report: capture.report + ' ' }, proof]
]) {
  test(name, () => {
    assert.deepEqual(bindCapture(request, { ...received, verified: true }, trusted),
      { report: null, reason: 'unverified_capture' });
  });
}
