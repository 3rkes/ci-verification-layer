import assert from 'node:assert/strict';
import test from 'node:test';

// Offline synthetic ledger. Reproduce from replay with npm test.
// Hand calculation: 60 ms + 60 whole seconds = 60 + 60000 = 60060 ms.
// Display to two decimal minutes: 60060 / 60000 = 1.001 -> "1.00".
// Dropping the 60 ms also displays "1.00", despite a different exact subtotal.
const ledger = [
  { value: 60, unit: 'ms' },
  { value: 60, unit: 's' },
  { value: 0, unit: 's' },
  { value: null, unit: 'ms' },
];

function milliseconds({ value, unit }) {
  if (value === null) return null;
  switch (unit) {
    case 'ms': return value;
    case 's': return value * 1000;
    default: throw new Error('Unknown duration unit');
  }
}

const measured = ledger.map(milliseconds);
const known = measured.filter(value => value !== null);
const subtotal = known.reduce((sum, value) => sum + value, 0);
const displayMinutes = ms => (ms / 60000).toFixed(2);

test('equal numerals retain their declared units', () => {
  assert.deepEqual(measured.slice(0, 2), [60, 60000]);
});

test('unknown and measured zero retain distinct ledger entries', () => {
  assert.deepEqual(measured.slice(2), [0, null]);
  assert.equal(known.length, 3);
});

test('matching rounded minutes can hide a missing millisecond entry', () => {
  const incompleteSubtotal = known.slice(1).reduce((sum, value) => sum + value, 0);
  assert.equal(subtotal, 60060);
  assert.equal(incompleteSubtotal, 60000);
  assert.equal(displayMinutes(subtotal), '1.00');
  assert.equal(displayMinutes(incompleteSubtotal), '1.00');
});
