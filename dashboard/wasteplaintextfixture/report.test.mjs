import assert from 'node:assert/strict';
import { spawnSync } from 'node:child_process';
import { readFileSync } from 'node:fs';
import { test } from 'node:test';

function run(name) {
  return spawnSync(process.execPath, ['--experimental-strip-types', 'report.ts', name], {
    cwd: new URL('.', import.meta.url)
  });
}

for (const name of ['complete', 'partial', 'partial-zero', 'verified-zero']) {
  test(name + ' matches the plain text snapshot byte for byte', () => {
    const result = run(name);
    assert.equal(result.status, 0, result.stderr.toString());
    const expected = readFileSync(new URL('./snapshots/' + name + '.txt', import.meta.url));
    assert.deepEqual(result.stdout, expected);
  });
}

test('unknown fixture produces no report', () => {
  const result = run('unobserved');
  assert.equal(result.status, 2);
  assert.equal(result.stdout.length, 0);
  assert.match(result.stderr.toString(), /Choose one fixture/);
});

test('zero observed minutes with a missing day stays incomplete', () => {
  const result = run('partial-zero');
  assert.equal(result.status, 0);
  const text = result.stdout.toString();
  assert.match(text, /^Status: Incomplete history$/m);
  assert.match(text, /^Observed CI minutes: 0 min [(]partial, 2\/3 days observed[)]$/m);
  assert.doesNotMatch(text, /verified zero/i);
});

test('complete history sums changes and retries and lists each flaky test once in order', () => {
  const result = run('complete');
  assert.equal(result.status, 0, result.stderr.toString());
  const text = result.stdout.toString();
  assert.match(text, /^History: 3\/3 days observed$/m);
  assert.match(text, /^Status: Complete$/m);
  // Sum counts across days (1/1, 1/3, 2/6) before taking the share.
  assert.match(text, /^Changes with a recorded agent signal: 4\/10 changes$/m);
  assert.match(text, /^Observed flaky retry time: 9 min$/m);
  assert.match(text, /^Observed flaky tests: test_cache, test_clock, test_queue$/m);
  assert.doesNotMatch(text, /partial|incomplete|verified zero|no observed changes|none recorded/i);
});
