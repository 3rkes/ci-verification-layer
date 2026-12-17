// Each candidate is a separate invented PR. All evidence is inline.
function candidate(pr) {
  const tree = 'a'.repeat(40);
  return {
    provenance: { repository: 'synthetic/example', pr, run: 100 + pr, attempt: 1,
      report: 'suite.json', head: tree, expectedTree: tree },
    marks: { repositoryPublic: true, reportPublic: true },
    testedTree: tree,
    inventory: { source: 'suite-manifest', tests: ['unit/example'] },
    attempts: { 'unit/example': 2 },
    observations: [
      { test: 'unit/example', attempt: 1, outcome: 'failed', duration: 2 },
      { test: 'unit/example', attempt: 2, outcome: 'passed', duration: 1 }
    ]
  };
}

function observationList(value) {
  if (!Array.isArray(value)) return [];
  // A malformed entry invalidates the list, even alongside a complete retry.
  for (const entry of value) {
    if (!entry || typeof entry !== 'object' || Array.isArray(entry) ||
        typeof entry.test !== 'string' || !entry.test.trim() ||
        Object.keys(entry).some(key => !['test', 'attempt', 'outcome', 'duration'].includes(key))) return [];
  }
  return value;
}

function evaluate(row) {
  const failed = [];
  if (row.marks?.repositoryPublic !== true || row.marks?.reportPublic !== true)
    failed.push('public-marks');
  const tree = row.testedTree;
  if (typeof tree !== 'string' || !/^[a-f0-9]{40}$/.test(tree) || tree !== row.provenance.expectedTree)
    failed.push('tested-tree');

  const tests = row.inventory?.tests;
  const observations = observationList(row.observations);
  const observed = new Set(observations.map(o => o.test));
  if (row.inventory?.source !== 'suite-manifest' || !Array.isArray(tests) || !tests.length ||
      tests.length !== new Set(tests).size || tests.length !== observed.size ||
      !tests.every(id => observed.has(id)))
    failed.push('independent-inventory');

  // Attempt counts come from the synthetic execution ledger, independently of results.
  const counts = Object.entries(row.attempts ?? {});
  const validResults = observations.every(o => Number.isSafeInteger(o.attempt) && o.attempt > 0 &&
    ['failed', 'passed'].includes(o.outcome) && Number.isFinite(o.duration) && o.duration >= 0);
  const complete = validResults && counts.length > 0 && counts.length === observed.size && counts.every(([id, count]) => {
    const entries = observations.filter(o => o.test === id);
    return Number.isSafeInteger(count) && count > 0 && entries.length === count &&
      new Set(entries.map(o => o.attempt)).size === count &&
      entries.every(o => o.attempt <= count);
  });
  if (!complete) failed.push('original-retry-proof');
  // Keep well-formed partial evidence, but never echo unrecognized payloads.
  const safe = validResults && Array.isArray(tests) && observations.every(o => tests.includes(o.test));
  return { ...row, observations: safe ? observations : [], failed };
}

function summarize(candidates) {
  const rows = candidates.map(evaluate);
  const prs = new Set(rows.map(r => JSON.stringify([r.provenance.repository, r.provenance.pr])));
  const eligible = new Set(rows.filter(r => !r.failed.length)
    .map(r => JSON.stringify([r.provenance.repository, r.provenance.pr])));
  return { screenedPRs: prs.size, eligiblePRs: eligible.size, rows };
}

module.exports = { candidate, summarize };
