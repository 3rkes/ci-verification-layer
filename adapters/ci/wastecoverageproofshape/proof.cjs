// The local oracle describes two independent synthetic traversals.
const oracle = [
  { path: 'by-run', partition: 'run-shard', rows: ['alpha', 'beta'] },
  { path: 'by-workflow', partition: 'workflow-shard', rows: ['beta', 'alpha'] },
];
const scope = { repository: 'mock/project', workflow: 'mock-check', window: 'mock-week' };

function binding(expected) {
  return { ...scope, path: expected.path, partition: expected.partition };
}

function matches(value, expected) {
  return Object.entries(binding(expected)).every(([key, wanted]) => value?.[key] === wanted);
}

function evaluate(submission, receipts) {
  const count = submission?.count;
  const submittedCount = Number.isSafeInteger(count) && count >= 0 ? count : null;
  const observed = new Set();
  const pages = Array.isArray(submission?.pages) ? submission.pages : [];
  const terminal = Array.isArray(receipts) ? receipts : [];
  let complete = pages.length === oracle.length && terminal.length === oracle.length;
  for (const expected of oracle) {
    const scoped = pages.filter(page => matches(page, expected));
    for (const page of scoped) {
      if (Array.isArray(page.rows)) {
        for (const row of page.rows) {
          if (expected.rows.includes(row)) observed.add(row);
        }
      }
    }
    const rows = scoped[0]?.rows;
    const exactRows = scoped.length === 1 && Array.isArray(rows) &&
      rows.length === expected.rows.length && expected.rows.every(row => rows.includes(row));
    const proofs = terminal.filter(proof => matches(proof, expected));
    const exhausted = proofs.length === 1 && proofs[0].next === null &&
      proofs[0].visited === expected.rows.length;
    complete &&= exactRows && exhausted;
  }
  return {
    submittedCount,
    verifiedRows: [...observed].sort(),
    fixtureRoster: complete && submittedCount === observed.size ? 'complete' : 'unknown',
    entireScope: 'unknown',
    production: false,
  };
}

module.exports = { evaluate };
