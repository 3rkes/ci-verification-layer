import assert from 'node:assert/strict';
import { execFileSync } from 'node:child_process';
import { mkdtempSync, writeFileSync, rmSync } from 'node:fs';
import { tmpdir } from 'node:os';
import { join } from 'node:path';
import test from 'node:test';

const expected = {
  title: 'Synthetic job investigation',
  jobs: [
    {run:'synthetic-run-11', attempt:1, job:'job-41', name:'Unit tests', event:'push', ref:'refs/heads/fixture'},
    {run:'synthetic-run-12', attempt:1, job:'job-42', name:'Unit tests', event:'pull_request', ref:'refs/pull/7/merge'}
  ],
  action: 'Compare the triggers for these two job records.'
};
const lines = [
  expected.title,
  'Unit tests | synthetic-run-11 attempt 1 | job-41 | push refs/heads/fixture',
  'Unit tests | synthetic-run-12 attempt 1 | job-42 | pull_request refs/pull/7/merge',
  expected.action
];

function verify(args, finding) {
  function render(format) {
    return execFileSync(process.execPath, ['investigation.js', format, ...args], {
      cwd: new URL('.', import.meta.url), encoding: 'utf8'
    });
  }
  assert.deepEqual(JSON.parse(render('json')), finding ? {...expected, finding} : expected);
  assert.equal(render('text'), [...lines, ...(finding ? [finding] : [])].join('\n') + '\n');
}

test('matching job names alone invite trigger comparison in text and JSON', () => verify([]));

test('independent equivalence for both run attempts supports the finding in text and JSON', () => {
  verify(['equivalent.json'], 'Duplicate run work established by synthetic-review-3.');
});

test('equivalence for another attempt leaves the finding withheld in text and JSON', t => {
  const dir = mkdtempSync(join(tmpdir(), 'synthetic-review-'));
  t.after(() => rmSync(dir, {recursive:true, force:true}));
  const file = join(dir, 'review.json');
  writeFileSync(file, JSON.stringify({
    id:'synthetic-review-4', finding:'equivalent',
    runs:[{run:'synthetic-run-11', attempt:1}, {run:'synthetic-run-12', attempt:2}]
  }));
  verify([file]);
});
