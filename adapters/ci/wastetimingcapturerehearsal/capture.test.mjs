import assert from 'node:assert/strict';
import { execFileSync } from 'node:child_process';
import { createHash } from 'node:crypto';
import { readFileSync } from 'node:fs';
import { test } from 'node:test';
import { fileURLToPath } from 'node:url';
import { capture } from './capture.mjs';

const evidence = JSON.parse(readFileSync(new URL('./evidence.json', import.meta.url)));
const expectedScope = {
  repository: 'synthetic/rehearsal',
  start: '2026-04-01T00:00:00Z',
  end: '2026-05-01T00:00:00Z',
};

function matchesScope(item) {
  return Object.entries(expectedScope).every(([key, value]) => item?.[key] === value);
}

// Test-only reader. Retain earlier observations if the cursor chain breaks.
function observe(data, { retention, roster }) {
  const jobs = new Map();
  const seen = new Set();
  let cursor = 'first';
  let exhausted = false;
  let consistent = true;
  for (const [index, page] of data.pages.entries()) {
    if (page.cursor !== cursor || seen.has(cursor)) break;
    seen.add(cursor);
    for (const row of page.jobs) {
      if (row.started < data.start || row.started >= data.end) continue;
      const id = [row.workflow, row.run, row.attempt, row.id].join('/');
      const prior = jobs.get(id);
      if (prior && (prior.started !== row.started || prior.seconds !== row.seconds)) {
        consistent = false;
      } else {
        jobs.set(id, row);
      }
    }
    cursor = page.next;
    if (cursor === null) {
      exhausted = page.exhausted === true && index === data.pages.length - 1;
      break;
    }
  }
  const ids = [...jobs.keys()].sort();
  const complete = matchesScope(data) && matchesScope(retention) && retention.retained === true
    && matchesScope(roster) && ids.length === roster.jobs.length
    && [...roster.jobs].sort().every((id, i) => id === ids[i])
    && exhausted && consistent;
  let gross = 0;
  let retry = 0;
  for (const row of jobs.values()) {
    gross += row.seconds;
    if (row.attempt > 1) retry += row.seconds;
  }
  return { complete, ids, count: jobs.size, gross, retry };
}

test('complete capture matches the independent roster and hand ledger', () => {
  const data = capture();
  assert.deepEqual(data.pages[0].jobs[0], data.pages[1].jobs[0]);
  assert.deepEqual(observe(data, evidence), {
    complete: true, ids: evidence.roster.jobs, count: 6, gross: 170, retry: 40,
  });
});

test('missing expected zero-duration audit partition prevents completeness', () => {
  const data = capture();
  data.pages[2].jobs = data.pages[2].jobs.filter(row => row.workflow !== 'audit');
  const result = observe(data, evidence);
  assert.equal(result.complete, false);
  assert.equal(result.count, 5);
  assert.equal(result.gross, 170);
  assert.equal(result.retry, 40);
});

test('absent retention prevents completeness with every job observed', () => {
  const result = observe(capture(), { roster: evidence.roster });
  assert.deepEqual(result, { complete: false, ids: evidence.roster.jobs, count: 6, gross: 170, retry: 40 });
});

test('repeated cursor preserves observed jobs without certifying exhaustion', () => {
  const data = capture();
  data.pages[2].next = 'second';
  data.pages.splice(3, 0, structuredClone(data.pages[1]));
  const result = observe(data, evidence);
  assert.deepEqual(result, { complete: false, ids: evidence.roster.jobs, count: 6, gross: 170, retry: 40 });
});

test('both proof documents must match the repository and exact window', () => {
  for (const document of ['roster', 'retention']) {
    for (const field of Object.keys(expectedScope)) {
      const other = structuredClone(evidence);
      other[document][field] = 'different';
      assert.equal(observe(capture(), other).complete, false);
    }
  }
});

test('offline generator reproduces the pinned bytes', () => {
  const command = fileURLToPath(new URL('./capture.mjs', import.meta.url));
  const output = () => execFileSync(process.execPath, [command]);
  const bytes = output();
  assert.deepEqual(output(), bytes);
  assert.equal(createHash('sha256').update(bytes).digest('hex'), 'edb3cff1ab8e351ce9706cf4c3fa40c08b8126374d9e0c1b25b2e8e03439670d');
});
