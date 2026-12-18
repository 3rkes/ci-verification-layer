'use strict';

function indexRows(rows) {
  const index = new Map();
  for (const row of rows) {
    if (index.has(row.id)) return null;
    index.set(row.id, row);
  }
  return index;
}

// Sanitized snapshots use exact UTC strings and rows of { id, unit, state, value }.
function comparePreviews(before, after) {
  const incomparable = { comparable: false };
  if (before.scopeKey !== after.scopeKey ||
      before.startUtc !== after.startUtc || before.endUtc !== after.endUtc) {
    return incomparable;
  }

  const previous = indexRows(before.rows);
  const current = indexRows(after.rows);
  if (!previous || !current) return incomparable;

  const diff = { added: [], removed: [], stateChanged: [], valueChanged: [], unchanged: [] };
  const ids = new Set([...previous.keys(), ...current.keys()]);
  for (const id of [...ids].sort()) {
    const left = previous.get(id);
    const right = current.get(id);
    if (!left) diff.added.push(id);
    else if (!right) diff.removed.push(id);
    else if (left.unit !== right.unit) return incomparable;
    else if (left.state !== right.state) diff.stateChanged.push(id);
    else if (left.state !== 'unknown' && left.value !== right.value) diff.valueChanged.push(id);
    else diff.unchanged.push(id);
  }
  return diff;
}

module.exports = { comparePreviews };
