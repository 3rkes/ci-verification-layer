const test = require('node:test');
const assert = require('node:assert/strict');
const { createHash } = require('node:crypto');

// Seal the role together with its own synthetic inventory. Parsing the sealed
// snapshot keeps subsequent edits to the source rows out of both cohorts.
function seal(role, rows) {
  const payload = JSON.stringify({ role, rows });
  return { payload, digest: createHash('sha256').update(payload).digest('hex') };
}

function open(sealed, role) {
  assert.equal(createHash('sha256').update(sealed.payload).digest('hex'), sealed.digest, 'seal mismatch');
  const cohort = JSON.parse(sealed.payload);
  assert.equal(cohort.role, role, 'wrong cohort role');
  return cohort.rows;
}

function inventory(rows, role) {
  const repos = new Set();
  const prs = new Set();
  const included = [];
  const excluded = [];
  for (const { repo, pr, language, reason } of rows) {
    const key = JSON.stringify([repo, pr]);
    assert.ok(!prs.has(key), 'duplicate repo/PR');
    prs.add(key);
    repos.add(repo);
    if (reason) {
      excluded.push({ role, repo, pr, language, reason });
    } else {
      included.push({ repo, pr, language });
    }
  }
  return { repos, included, excluded };
}

function partition(candidateSeal, holdoutSeal) {
  const candidate = inventory(open(candidateSeal, 'candidate'), 'candidate');
  const holdout = inventory(open(holdoutSeal, 'holdout'), 'holdout');
  for (const repo of holdout.repos) {
    assert.ok(!candidate.repos.has(repo), 'repository spans cohorts');
  }
  return {
    selection: candidate.included,
    candidatePRs: candidate.included.length,
    holdoutPRs: holdout.included.length,
    candidateRepos: new Set(candidate.included.map(row => row.repo)).size,
    holdoutRepos: new Set(holdout.included.map(row => row.repo)).size,
    excluded: [...candidate.excluded, ...holdout.excluded],
  };
}

const candidateRows = [
  { repo: 'synthetic-a', pr: 1, language: 'Go' },
  { repo: 'synthetic-a', pr: 2, language: 'Python', reason: 'missing outcomes' },
  { repo: 'synthetic-a', pr: 3, language: 'Go' },
];
const holdoutRows = [
  { repo: 'synthetic-b', pr: 1, language: 'Python' },
  { repo: 'synthetic-c', pr: 1, language: 'Go', reason: 'missing inventory' },
];
const candidate = seal('candidate', candidateRows);
const holdout = seal('holdout', holdoutRows);

test('disjoint cohorts retain language-specific provenance and count eligible identities', () => {
  assert.deepEqual(partition(candidate, holdout), {
    selection: [candidateRows[0], candidateRows[2]],
    candidatePRs: 2, holdoutPRs: 1, candidateRepos: 1, holdoutRepos: 1,
    excluded: [
      { role: 'candidate', ...candidateRows[1] },
      { role: 'holdout', ...holdoutRows[1] },
    ],
  });
});

test('changing only the holdout inventory cannot change selection', () => {
  const extended = seal('holdout', [...holdoutRows, { repo: 'synthetic-d', pr: 3, language: 'Go' }]);
  const result = partition(candidate, extended);
  assert.equal(result.holdoutPRs, 2);
  assert.deepEqual(result.selection, partition(candidate, holdout).selection);
});

for (const [role, rows] of [['candidate', candidateRows], ['holdout', holdoutRows]]) {
  test('reject repeated repo/PR in ' + role + ' even under a different language', () => {
    const duplicate = seal(role, [...rows, { ...rows[0], language: 'TypeScript' }]);
    assert.throws(() => partition(role === 'candidate' ? duplicate : candidate,
      role === 'holdout' ? duplicate : holdout), /duplicate repo\/PR/);
  });
}

for (const pr of [1, 99]) {
  test('reject shared repository even on an excluded holdout row, PR ' + pr, () => {
    const overlap = seal('holdout', [{ ...holdoutRows[1], repo: 'synthetic-a', pr }]);
    assert.throws(() => partition(candidate, overlap), /repository spans cohorts/);
  });
}

test('reject role substitution and post-seal changes', () => {
  assert.throws(() => partition(holdout, candidate), /wrong cohort role/);
  for (const original of [candidate, holdout]) {
    const modified = { ...original, payload: original.payload + ' ' };
    assert.throws(() => partition(original === candidate ? modified : candidate,
      original === holdout ? modified : holdout), /seal mismatch/);
  }
});
