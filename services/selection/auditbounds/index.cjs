'use strict';

const categories = ['confirmed', 'excluded', 'clueOnly', 'unresolved'];

function confirmedShareBounds(totals) {
  if (!totals || typeof totals !== 'object' || Array.isArray(totals)) return 'unknown';

  if (!categories.every(key => Object.hasOwn(totals, key))) return 'unknown';
  const { confirmed, excluded, clueOnly, unresolved } = totals;
  const units = [confirmed, excluded, clueOnly, unresolved];
  if (!units.every(value => Number.isSafeInteger(value) && value >= 0)) return 'unknown';

  const total = confirmed + excluded + clueOnly + unresolved;
  if (!Number.isSafeInteger(total) || total === 0) return 'unknown';

  // Allocate none or all of the clue-only and unresolved units to confirmed.
  return { lower: `${confirmed}/${total}`, upper: `${total - excluded}/${total}` };
}

module.exports = { confirmedShareBounds };
