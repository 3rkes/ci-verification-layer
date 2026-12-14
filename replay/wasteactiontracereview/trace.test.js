import assert from 'node:assert/strict';
import { readFileSync } from 'node:fs';
import test from 'node:test';

const read = name => readFileSync(new URL(name, import.meta.url), 'utf8');
const source = JSON.parse(read('jobs.json'));
const suggestion = 'Review duplicate setup steps';
const limitation = 'Synthetic observations only. The effect of this suggestion has not been measured.';

// Handwritten acceptance ledger. The reports and raw timestamps are separate inputs.
const ledger = {
  group: 'atlas', suggestion,
  jobs: [
    { id: 'atlas-1', name: 'atlas linux', observedSeconds: 60 },
    { id: 'atlas-2', name: 'atlas docs', observedSeconds: 0 },
    { id: 'atlas-3', name: 'atlas mac', observedSeconds: null },
  ],
  knownObservedSeconds: 60, limitation,
};

test('waste action ledger reconciles named jobs and observed time', () => {
  const jobs = source.filter(job => job.group === ledger.group).map(job => ({
    id: job.id, name: job.name,
    observedSeconds: job.end === null ? null : job.end - job.start,
  }));
  assert.deepEqual(jobs, ledger.jobs);
  assert.equal(jobs.reduce((sum, job) => sum + (job.observedSeconds ?? 0), 0), ledger.knownObservedSeconds);
});

const json = read('report.json');
const text = read('report.txt');
const expectedLines = [
  'Group: atlas', 'Suggestion: ' + suggestion,
  'Job: atlas-1 | atlas linux | 60 s',
  'Job: atlas-2 | atlas docs | 0 s',
  'Job: atlas-3 | atlas mac | unknown',
  'Known observed time: 60 s', 'Limitation: ' + limitation,
];

function checkText(candidate) {
  assert.deepEqual(candidate.trimEnd().split('\n'), expectedLines);
}

function checkJson(candidate) {
  assert.deepEqual(JSON.parse(candidate), ledger);
}

function mutateJson(change) {
  const report = JSON.parse(json);
  change(report);
  return JSON.stringify(report);
}

test('waste action text and JSON trace the suggestion', () => {
  checkText(text);
  checkJson(json);
});

const mutations = [
  ['wrong group', text.replace('Group: atlas', 'Group: ember'), r => { r.group = 'ember'; }],
  ['missing limitation', text.split('Limitation:')[0], r => { delete r.limitation; }],
  ['claimed result', text + 'Result: Setup duplication was eliminated.\n', r => { r.result = 'Setup duplication was eliminated.'; }],
  ['savings claim', text + 'Saved: 60 seconds\n', r => { r.savedSeconds = 60; }],
  ['foreign named job', text.replace('atlas-1 | atlas linux', 'ember-1 | ember linux'), r => {
    Object.assign(r.jobs[0], { id: 'ember-1', name: 'ember linux' });
  }],
  ['unknown counted as zero', text.replace('unknown', '0 s'), r => { r.jobs[2].observedSeconds = 0; }],
  ['incorrect observed total', text.replace('Known observed time: 60', 'Known observed time: 61'),
    r => { r.knownObservedSeconds = 61; }],
];

for (const [fault, mutatedText, change] of mutations) {
  test('waste action text rejects ' + fault, () => {
    assert.throws(() => checkText(mutatedText), assert.AssertionError);
  });
  test('waste action JSON rejects ' + fault, () => {
    assert.throws(() => checkJson(mutateJson(change)), assert.AssertionError);
  });
}
