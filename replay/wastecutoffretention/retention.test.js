import assert from 'node:assert/strict';
import test from 'node:test';

// Synthetic UTC day offsets. The requested half-open interval spans 30 days.
const expectedWindow = { start: 0, end: 30 };
const full = {
  retainedFrom: 0, retainedUntil: 30,
  pages: [{ cursor: 'first', next: 'second', minutes: [8] },
          { cursor: 'second', next: null, minutes: [5] }],
};
const truncated = {
  retainedFrom: 9, retainedUntil: 30,
  pages: [{ cursor: 'first', next: 'last', minutes: [6, 4] },
          { cursor: 'last', next: null, minutes: [3] }],
};

function audit(observation) {
  let next = 'first';
  let observedMinutes = 0;
  for (const page of observation.pages) {
    assert.notEqual(next, null, 'unexpected page after exhaustion');
    assert.equal(page.cursor, next, 'broken cursor chain');
    for (const minutes of page.minutes) observedMinutes += minutes;
    next = page.next;
  }
  const complete = next === null &&
    observation.retainedFrom <= expectedWindow.start &&
    observation.retainedUntil >= expectedWindow.end;
  return { complete, observedMinutes, totalMinutes: complete ? observedMinutes : null };
}

test('30 retained days and exhausted pages prove the 13-minute total', () => {
  assert.deepEqual(audit(full), { complete: true, observedMinutes: 13, totalMinutes: 13 });
});

test('21 retained days reject a same-total complete claim and preserve 13 observed minutes', () => {
  const result = audit(truncated);
  assert.deepEqual(result, { complete: false, observedMinutes: 13, totalMinutes: null });
  assert.notDeepEqual(result, { complete: true, observedMinutes: 13, totalMinutes: 13 });
});

test('empty exhausted pages distinguish measured zero from an unknown 30-day total', () => {
  const pages = [{ cursor: 'first', next: null, minutes: [] }];
  assert.deepEqual(audit({ ...full, pages }), { complete: true, observedMinutes: 0, totalMinutes: 0 });
  assert.deepEqual(audit({ ...truncated, pages }), { complete: false, observedMinutes: 0, totalMinutes: null });
});

test('30 retained days with a pending page preserve only the observed subtotal', () => {
  assert.deepEqual(audit({ ...full, pages: [full.pages[0]] }),
    { complete: false, observedMinutes: 8, totalMinutes: null });
});
