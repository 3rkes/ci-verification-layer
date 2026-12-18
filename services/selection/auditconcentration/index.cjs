'use strict';

// One entry per PR in a complete cohort. Null withholds the entire share.
function topKShare(units, k) {
  if (!Array.isArray(units) || !Number.isSafeInteger(k) || k < 1 || k > units.length) {
    return null;
  }

  const ranked = [];
  let denominator = 0;
  for (let i = 0; i < units.length; i++) {
    if (!Object.hasOwn(units, i)) return null;
    const value = units[i];
    if (!Number.isSafeInteger(value) || value < 0) return null;
    denominator += value;
    if (!Number.isSafeInteger(denominator)) return null;
    ranked.push(value);
  }
  if (denominator === 0) return null;

  ranked.sort((a, b) => b - a);
  const cutoff = ranked[k - 1];
  let numerator = 0;
  let tieCount = 0;
  for (let i = 0; i < ranked.length; i++) {
    if (i < k) numerator += ranked[i];
    if (ranked[i] === cutoff) tieCount++;
  }
  return { numerator, denominator, tieCount };
}

module.exports = { topKShare };
