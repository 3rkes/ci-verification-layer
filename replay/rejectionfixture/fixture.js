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

function evaluate(row) {
  const failed = [];
  if (row.marks?.repositoryPublic !== true || row.marks?.reportPublic !== true)
    failed.push('public-marks');
  if (!/^[a-f0-9]{40}$/.test(row.testedTree ?? '') || row.testedTree !== row.provenance.expectedTree)
    failed.push('tested-tree');

  const tests = row.inventory?.tests;
  const observations = row.observations ?? [];
  const observed = new Set(observations.map(o => o.test));
  if (row.inventory?.source !== 'suite-manifest' || !Array.isArray(tests) || !tests.length ||
      tests.length !== new Set(tests).size || tests.length !== observed.size ||
      !tests.every(id => observed.has(id)))
    failed.push('independent-inventory');

  // Attempt counts come from the synthetic execution ledger, independently of results.
  const counts = Object.entries(row.attempts ?? {});
  const complete = counts.length > 0 && counts.length === observed.size && counts.every(([id, count]) => {
    const entries = observations.filter(o => o.test === id);
    return Number.isSafeInteger(count) && count > 0 && entries.length === count &&
      new Set(entries.map(o => o.attempt)).size === count &&
      entries.every(o => Number.isInteger(o.attempt) && o.attempt >= 1 && o.attempt <= count &&
        ['failed', 'passed'].includes(o.outcome) && Number.isFinite(o.duration) && o.duration >= 0);
  });
  if (!complete) failed.push('original-retry-proof');
  return { ...row, failed };
}

function summarize(candidates) {
  const rows = candidates.map(evaluate);
  const prs = new Set(rows.map(r => JSON.stringify([r.provenance.repository, r.provenance.pr])));
  const eligible = new Set(rows.filter(r => !r.failed.length)
    .map(r => JSON.stringify([r.provenance.repository, r.provenance.pr])));
  return { screenedPRs: prs.size, eligiblePRs: eligible.size, rows };
}

module.exports = { candidate, summarize };
