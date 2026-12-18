'use strict';

const order = ['missing', 'partial', 'complete'];
const compare = (a, b) => a < b ? -1 : a > b ? 1 : 0;

// IDs are strings and both boundaries are canonical UTC ISO timestamps.
// Coverage is precomputed independently of the measured value.
function planSections(scopedMetrics) {
  const scopes = new Map();
  for (const { cohortId, startUtc, endUtc, sectionId, coverage } of scopedMetrics) {
    const rank = order.indexOf(coverage);
    if (rank === -1) throw new TypeError('Unknown coverage');

    const key = JSON.stringify([cohortId, startUtc, endUtc]);
    if (!scopes.has(key)) {
      scopes.set(key, { cohortId, startUtc, endUtc, sections: new Map() });
    }
    const sections = scopes.get(key).sections;
    const previous = sections.get(sectionId);
    if (previous === undefined || rank < order.indexOf(previous)) {
      sections.set(sectionId, coverage);
    }
  }

  return [...scopes.values()]
    .sort((a, b) => compare(a.cohortId, b.cohortId) ||
      compare(a.startUtc, b.startUtc) || compare(a.endUtc, b.endUtc))
    .map(({ sections, ...scope }) => ({
      ...scope,
      sections: [...sections].map(([sectionId, coverage]) => ({ sectionId, coverage }))
        .sort((a, b) => order.indexOf(a.coverage) - order.indexOf(b.coverage) ||
          compare(a.sectionId, b.sectionId)),
    }));
}

module.exports = { planSections };
