const windowStart = Date.UTC(2026, 0, 1);
const windowEnd = Date.UTC(2026, 0, 2);

function hasJobID(row) {
  return row !== null && typeof row === 'object' && !Array.isArray(row) &&
    Object.hasOwn(row, 'id') && typeof row.id === 'string' && row.id.length > 0;
}

function evaluate(roster, observations) {
  const rows = new Map();
  const evidence = new Map();
  const declarations = new Map();
  const conflicts = new Set();
  if (!Array.isArray(roster) || !Array.isArray(observations)) {
    return { rows, complete: false, startedDenominator: null };
  }
  let complete = true;

  for (const row of roster) {
    if (!hasJobID(row)) {
      complete = false;
      continue;
    }
    if (evidence.has(row.id) || !['start', 'end', 'neverStarted'].every(key => Object.hasOwn(row, key))) {
      complete = false;
      conflicts.add(row.id);
    }
    evidence.set(row.id, row);
  }
  for (const observation of observations) {
    if (!hasJobID(observation)) {
      complete = false;
      continue;
    }
    const { id } = observation;
    const state = Object.hasOwn(observation, 'state') ? observation.state : undefined;
    if (!evidence.has(id)) complete = false;
    if (declarations.has(id) && declarations.get(id) !== state) conflicts.add(id);
    declarations.set(id, state);
  }

  for (const [id, { start, end, neverStarted }] of evidence) {
    const state = declarations.get(id);
    if (conflicts.has(id)) {
      complete = false;
      continue;
    }
    if (state === 'never-started' && neverStarted === true && start === null && end === null) continue;
    if (state !== 'canceled' || neverStarted !== false || !Number.isSafeInteger(start)) {
      complete = false;
      continue;
    }
    let durationMs = null;
    if (end !== null) {
      if (Number.isSafeInteger(end) && end >= start && Number.isSafeInteger(end - start)) {
        durationMs = end - start;
      } else {
        complete = false;
      }
    }
    if (start >= windowStart && start < windowEnd) rows.set(id, durationMs);
  }
  return { rows, complete, startedDenominator: complete ? rows.size : null };
}

module.exports = { evaluate };
