import assert from 'node:assert/strict';
import test from 'node:test';

const common = {
  runId: 'run-001', attemptId: 'attempt-01', jobId: 'job-007',
  attemptName: 'first attempt', jobName: 'unit tests'
};
const target = Object.freeze({ ...common, repository: 'fixture-repo-701' });
const control = Object.freeze({ ...common, repository: 'fixture-repo-702' });
const jobFields = ['repository', 'runId', 'attemptId', 'jobId'];

function jobKey(job) {
  return JSON.stringify(jobFields.map(field => job[field]));
}

function createRunner(jobs) {
  const roster = new Map(jobs.map(job => [jobKey(job), job]));
  let sequence = 0;

  function issue(job) {
    const entry = roster.get(jobKey(job));
    if (!entry) throw new Error('Unknown synthetic job');
    const invocationId = `synthetic-invocation-${++sequence}`;
    const identity = Object.freeze({
      repository: entry.repository, runId: entry.runId,
      attemptId: entry.attemptId, jobId: entry.jobId, invocationId
    });
    return {
      identity,
      accepts(artifact) {
        return Object.entries(identity).every(([field, value]) =>
          Object.hasOwn(artifact, field) && artifact[field] === value);
      }
    };
  }

  return { jobs: [...roster.values()], issue };
}

function artifact(receipt) {
  return { ...receipt.identity, contents: 'synthetic result', finishedAt: '2000-01-01T00:00:00Z' };
}

function pair() {
  const runner = createRunner([target, control]);
  return { targetReceipt: runner.issue(target), controlReceipt: runner.issue(control) };
}

test('both namespace-qualified jobs survive in either input order', () => {
  for (const jobs of [[target, control], [control, target]]) {
    assert.deepEqual(createRunner(jobs).jobs, jobs);
  }
});

test('each receipt accepts its own artifact', () => {
  for (const receipt of Object.values(pair())) {
    assert.equal(receipt.accepts(artifact(receipt)), true);
  }
});

test('both receipts reject swapped artifacts with equal contents and timing', () => {
  const { targetReceipt, controlReceipt } = pair();
  const a = artifact(targetReceipt);
  const b = artifact(controlReceipt);
  assert.equal(a.contents, b.contents);
  assert.equal(a.finishedAt, b.finishedAt);
  assert.equal(targetReceipt.accepts(b), false);
  assert.equal(controlReceipt.accepts(a), false);
});

test('changing only one identity field rejects the artifact', () => {
  const { targetReceipt, controlReceipt } = pair();
  const changes = {
    repository: control.repository, runId: 'run-002', attemptId: 'attempt-02',
    jobId: 'job-008', invocationId: controlReceipt.identity.invocationId
  };
  for (const [field, value] of Object.entries(changes)) {
    assert.equal(targetReceipt.accepts({ ...artifact(targetReceipt), [field]: value }), false, field);
  }
});

test('an artifact missing any required identity field is rejected', () => {
  const { targetReceipt } = pair();
  for (const field of [...jobFields, 'invocationId']) {
    const incomplete = artifact(targetReceipt);
    delete incomplete[field];
    assert.equal(targetReceipt.accepts(incomplete), false, field);
  }
});

test('a second invocation for the same job cannot consume the first invocation artifact', () => {
  const runner = createRunner([target]);
  const first = runner.issue(target);
  const second = runner.issue(target);
  assert.equal(second.accepts(artifact(first)), false);
  assert.equal(first.accepts(artifact(second)), false);
});
