const lower = '2026-04-01T12:34:56Z';
const upper = '2026-05-01T12:34:56Z';

function precise(row) {
  if (row.precision !== 'second' || typeof row.start !== 'string' ||
      !/^\d{4}-\d{2}-\d{2}T\d{2}:\d{2}:\d{2}Z$/.test(row.start)) return false;
  const ms = Date.parse(row.start);
  return Number.isFinite(ms) &&
    new Date(ms).toISOString() === row.start.slice(0, -1) + '.000Z';
}

function summarize(roster, page) {
  const inside = [];
  const outside = [];
  const unresolved = [];
  let knownSeconds = 0;
  for (const id of new Set(roster)) {
    const matches = page.filter(row => row?.id === id);
    const first = matches[0];
    if (!first || !matches.every(row => precise(row) && row.start === first.start &&
        row.seconds === first.seconds) || !Number.isSafeInteger(first.seconds) ||
        first.seconds < 0) {
      unresolved.push(id);
    } else if (first.start < lower || first.start >= upper) {
      outside.push(id);
    } else {
      inside.push(id);
      knownSeconds += first.seconds;
    }
  }
  return { inside, outside, unresolved, knownSeconds, rosterComplete: unresolved.length === 0 };
}

module.exports = { summarize };
