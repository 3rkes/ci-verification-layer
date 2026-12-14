import assert from 'node:assert/strict';
import test from 'node:test';

// Each ID identifies an original acquisition, including when its rows are copied.
const control = { capture: 'capture-A', runs: 8, failures: 0, elapsedSeconds: 120 };
const target = { capture: 'capture-B', runs: 8, failures: 0, elapsedSeconds: 90 };
const independent = { control, target };
const reused = { control, target: { ...target, capture: 'capture-A' } };

function assess({ control, target }) {
  if (!control.capture || !target.capture) return 'unknown capture';
  if (control.capture === target.capture) return 'reject reused capture';
  return 'independent captures';
}

test('distinct source captures qualify for the synthetic comparison', () => {
  assert.equal(assess(independent), 'independent captures');
});

test('reused source capture invalidates the same apparent improvement', () => {
  for (const role of ['control', 'target']) {
    const { capture: first, ...firstMetrics } = independent[role];
    const { capture: second, ...secondMetrics } = reused[role];
    assert.deepEqual(firstMetrics, secondMetrics);
  }
  assert.equal(assess(reused), 'reject reused capture');
});

test('missing capture provenance leaves independence unknown', () => {
  assert.equal(assess({ control, target: { ...target, capture: null } }), 'unknown capture');
});
