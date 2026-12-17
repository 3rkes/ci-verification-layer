'use strict';

const files = ['f1', 'f2'];

function isMap(value) {
  return value != null && typeof value === 'object' &&
    [Object.prototype, null].includes(Object.getPrototypeOf(value));
}

function fileHit(file) {
  const { statementMap, s } = file ?? {};
  if (!isMap(statementMap) || !isMap(s)) return null;

  const ids = Object.keys(statementMap);
  if (!ids.length || ids.length !== Object.keys(s).length) return null;

  let hit = false;
  for (const id of ids) {
    if (!Object.hasOwn(s, id)) return null;
    const count = s[id];
    if (!Number.isSafeInteger(count) || count < 0) return null;
    if (count > 0) hit = true;
  }
  return hit;
}

function statementHits(input, exitStatus) {
  const { scope, assertions, coverage } = input ?? {};
  const failedAssertions = [];
  if (Array.isArray(assertions)) {
    assertions.forEach((assertion, index) => {
      if (assertion?.status === 'failed') failedAssertions.push(`a${index + 1}`);
    });
  }

  const unknown = {
    exitStatus, failedAssertions, hits: null, misses: null, runFullSuite: true,
  };
  if (scope !== 'isolated' || !Array.isArray(assertions) || assertions.length !== 1 ||
      !['passed', 'failed'].includes(assertions[0]?.status) ||
      !isMap(coverage) || Object.keys(coverage).length !== files.length) return unknown;

  const hits = [];
  for (const alias of files) {
    if (!Object.hasOwn(coverage, alias)) return unknown;
    const hit = fileHit(coverage[alias]);
    if (hit === null) return unknown;
    if (hit) hits.push(alias);
  }
  return { ...unknown, hits };
}

module.exports = { statementHits };
