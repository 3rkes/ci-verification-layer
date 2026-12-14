import assert from 'node:assert/strict';
import test from 'node:test';
import { replay } from '../replay.js';

// Handwritten synthetic inputs. Null means the corresponding source was absent.
const changes = [
  { id: 'elm', author: 'human', retries: [{ seconds: 8, flakySeconds: 3 }] },
  { id: 'ash', author: null, retries: [{ seconds: 5, flakySeconds: null }] },
  { id: 'oak', author: 'agent', retries: [{ seconds: 2, flakySeconds: 0 }] },
];
const history = { version: 1, runs: [{
  pr: 'elm', run_id: 'full', complete: true, suite: ['leaf', 'root'],
  results: [
    { observation_id: 'l', test_id: 'leaf', outcome: 'passed', duration_ms: 4000, flaky: false },
    { observation_id: 'r', test_id: 'root', outcome: 'passed', duration_ms: 6000, flaky: false },
  ],
  before: [{ test_id: 'leaf', action: 'run' }, { test_id: 'root', action: 'run' }],
  after: [{ test_id: 'leaf', action: 'skip', reason: 'synthetic disjoint coverage' }, { test_id: 'root', action: 'run' }],
}] };

const expected = {
  authors: { elm: 0, ash: null, oak: 1 },
  verifiedFlakySeconds: { elm: 3, ash: null, oak: 0 },
  retrySeconds: 15, verifiedSubtotalSeconds: 3,
  observedSuiteSeconds: 10, modeledSavedSeconds: 4, actualSavedSeconds: null,
};

function verify(view) {
  const authors = {};
  const verifiedFlakySeconds = {};
  let retrySeconds = 0;
  let verifiedSubtotalSeconds = 0;
  for (const { id, author, retries } of changes) {
    authors[id] = author === null ? null : Number(author === 'agent');
    const [retry] = retries;
    retrySeconds += retry.seconds;
    verifiedFlakySeconds[id] = retry.flakySeconds;
    verifiedSubtotalSeconds += retry.flakySeconds ?? 0;
  }
  const report = replay(history);
  const observedSuiteSeconds = history.runs[0].results.reduce((sum, result) => sum + result.duration_ms / 1000, 0);
  assert.deepEqual(view, {
    authors, verifiedFlakySeconds, retrySeconds, verifiedSubtotalSeconds, observedSuiteSeconds,
    modeledSavedSeconds: report.after.estimated_saved_ms / 1000, actualSavedSeconds: null,
  });
}

test('partial evidence preserves verified observations and modeled savings', () => verify(expected));

const negatives = [
  ['missing author reported as observed zero', { authors: { ...expected.authors, ash: 0 } }],
  ['missing test observation reported as observed zero', { verifiedFlakySeconds: { ...expected.verifiedFlakySeconds, ash: 0 } }],
  ['same total agent count assigned to unknown author', { authors: { elm: 0, ash: 1, oak: 0 } }],
  ['same total verified flaky time reassigned to unobserved tests', { verifiedFlakySeconds: { elm: 0, ash: 3, oak: 0 } }],
  ['retry duration presented as verified flaky time', { verifiedSubtotalSeconds: 15 }],
  ['modeled savings presented as actual savings', { actualSavedSeconds: 4 }],
  ['observed work presented as modeled savings', { modeledSavedSeconds: 10 }],
];
for (const [name, change] of negatives) {
  test('rejects ' + name, () => assert.throws(() => verify({ ...expected, ...change }), assert.AssertionError));
}
