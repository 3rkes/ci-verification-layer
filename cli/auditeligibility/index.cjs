'use strict';

const measures = ['run', 'job'];

function invalidInput() {
  const error = new TypeError('INVALID_INPUT');
  error.code = 'INVALID_INPUT';
  throw error;
}

function isRecord(value) {
  return value !== null && typeof value === 'object' && !Array.isArray(value);
}

function isCount(value) {
  return Number.isSafeInteger(value) && value >= 0;
}

function validateInterval(interval) {
  if (interval === null) return;
  if (!isRecord(interval) || !isCount(interval.lower) ||
      !isCount(interval.upper) || interval.lower > interval.upper) {
    invalidInput();
  }
}

// Rows use { id, run, job }, with each measure either null or { lower, upper }.
// Minima use { run, job }. Validate the entire batch before making decisions.
function evaluate(rows, minima) {
  if (!Array.isArray(rows) || !isRecord(minima) ||
      !measures.every((measure) => isCount(minima[measure]))) {
    invalidInput();
  }

  const ids = new Set();
  for (const row of rows) {
    if (!isRecord(row) || typeof row.id !== 'string' ||
        row.id.length === 0 || ids.has(row.id)) {
      invalidInput();
    }
    ids.add(row.id);
    for (const measure of measures) validateInterval(row[measure]);
  }

  return rows.map((row) => {
    const failed = [];
    const unknown = [];
    for (const measure of measures) {
      const interval = row[measure];
      const minimum = minima[measure];
      if (interval === null) {
        unknown.push(measure);
      } else if (interval.upper < minimum) {
        failed.push(measure);
      } else if (interval.lower < minimum) {
        unknown.push(measure);
      }
    }

    const decision = failed.length ? 'exclude' : unknown.length ? 'defer' : 'qualify';
    return { id: row.id, decision, failed, unknown };
  });
}

module.exports = { evaluate };
