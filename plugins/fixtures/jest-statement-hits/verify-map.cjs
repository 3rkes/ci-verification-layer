'use strict';

const { statementHits } = require('./observe.cjs');

// Independent synthetic source inventory, keyed by file and statement ID.
// Each tuple records start line, start column, end line and end column.
const source = {
  f1: { first: [1, 0, 1, 5], last: [3, 2, 4, 6] },
  f2: { first: [2, 1, 2, 7], last: [5, 0, 5, 8] },
};

function verifyMap(input, exitStatus) {
  const result = statementHits(input, exitStatus);
  if (result.hits === null) return result;

  for (const [alias, expected] of Object.entries(source)) {
    const { statementMap, path } = input.coverage[alias];
    if ((path !== undefined && path !== alias) ||
        Object.keys(statementMap).length !== Object.keys(expected).length) {
      return { ...result, hits: null };
    }
    for (const [id, [line, column, endLine, endColumn]] of Object.entries(expected)) {
      const span = statementMap[id];
      if (!Object.hasOwn(statementMap, id) ||
          span?.start?.line !== line || span.start.column !== column ||
          span?.end?.line !== endLine || span.end.column !== endColumn) {
        return { ...result, hits: null };
      }
    }
  }
  return result;
}

module.exports = { verifyMap };
