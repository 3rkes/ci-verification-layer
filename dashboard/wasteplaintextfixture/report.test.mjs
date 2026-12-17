import assert from 'node:assert/strict';
import { spawnSync } from 'node:child_process';
import { copyFileSync, mkdtempSync, readFileSync, rmSync, writeFileSync } from 'node:fs';
import { tmpdir } from 'node:os';
import { join } from 'node:path';
import { test } from 'node:test';

function run(name, cwd = new URL('.', import.meta.url)) {
  return spawnSync(process.execPath, ['--experimental-strip-types', 'report.ts', name], {
    cwd
  });
}

for (const name of ['complete', 'partial', 'partial-zero', 'unobserved', 'verified-zero']) {
  test(name + ' matches the plain text snapshot byte for byte', () => {
    const result = run(name);
    assert.equal(result.status, 0, result.stderr.toString());
    const expected = readFileSync(new URL('./snapshots/' + name + '.txt', import.meta.url));
    assert.deepEqual(result.stdout, expected);
  });
}

test('unknown fixture produces no report', () => {
  const result = run('missing-fixture');
  assert.equal(result.status, 2);
  assert.equal(result.stdout.length, 0);
  assert.match(result.stderr.toString(), /Choose one fixture/);
});

test('unobserved history leaves time, agent signals and flaky evidence unknown', () => {
  const result = run('unobserved');
  assert.equal(result.status, 0, result.stderr.toString());
  const text = result.stdout.toString();
  assert.match(text, /^History: 0\/3 days observed$/m);
  assert.match(text, /^Status: Incomplete history$/m);
  assert.match(text, /^Observed CI minutes: Unknown$/m);
  assert.match(text, /^Observed unrelated-test time: Unknown$/m);
  assert.match(text, /^Changes with a recorded agent signal: Unknown$/m);
  assert.match(text, /^Observed flaky retry time: Unknown$/m);
  assert.match(text, /^Observed flaky tests: Unknown$/m);
});

test('three measured empty days verify zero CI minutes', () => {
  const result = run('verified-zero');
  assert.equal(result.status, 0, result.stderr.toString());
  const text = result.stdout.toString();
  assert.match(text, /^History: 3\/3 days observed$/m);
  assert.match(text, /^Status: Verified zero CI minutes$/m);
  assert.match(text, /^Observed CI minutes: 0 min$/m);
  assert.doesNotMatch(text, /unknown|partial|incomplete/i);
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

function isolatedReport(t) {
  const cwd = mkdtempSync(join(tmpdir(), 'waste-plaintext-'));
  t.after(() => rmSync(cwd, { recursive: true, force: true }));
  for (const file of ['report.ts', 'package.json']) {
    copyFileSync(new URL(file, import.meta.url), join(cwd, file));
  }
  const { complete } = JSON.parse(readFileSync(new URL('./cases.json', import.meta.url), 'utf8'));
  return (name, counts, overrides = []) => {
    const days = counts.map(([changesWithAgentSignal, changes], index) => ({
      ...complete.days[index], changesWithAgentSignal, changes, ...overrides[index]
    }));
    if (name === 'partial') days[2] = null;
    writeFileSync(join(cwd, 'cases.json'), JSON.stringify({ [name]: { days } }));
    return run(name, cwd);
  };
}

test('combined daily counts preserve a one-change gap beyond safe integer precision', t => {
  const report = isolatedReport(t);
  const max = [Number.MAX_SAFE_INTEGER, Number.MAX_SAFE_INTEGER];
  for (const name of ['complete', 'partial']) {
    const suffix = name === 'partial' ? ' (partial, 2/3 days observed)' : '';
    for (const counts of [[max, [1, 2], [0, 0]], [[1, 2], max, [0, 0]]]) {
      const result = report(name, counts);
      assert.equal(result.status, 0, result.stderr.toString());
      assert.ok(result.stdout.toString().includes(
        'Changes with a recorded agent signal: 9007199254740992/9007199254740993 changes' + suffix + '\n'));
    }
  }
});

test('daily agent overcount cannot hide in a valid aggregate', t => {
  const report = isolatedReport(t);
  for (const name of ['complete', 'partial']) {
    const result = report(name, [[2, 1], [0, 2], [0, 0]]);
    assert.equal(result.stdout.length, 0, result.stdout.toString());
    assert.equal(result.status, 1);
    assert.match(result.stderr.toString(), /Invalid daily agent counts/);
  }
});

for (const name of ['complete', 'partial']) {
  test(name + ' rejects invalid daily agent counts', t => {
    const report = isolatedReport(t);
    const unsafe = Number.MAX_SAFE_INTEGER + 1;
    for (const pair of [[-1, 1], [0, -1], [0.5, 1], [0, 1.5], [0, unsafe], [unsafe, unsafe], [1, 0]]) {
      const result = report(name, [[0, 0], pair, [0, 0]]);
      assert.equal(result.stdout.length, 0, JSON.stringify(pair));
      assert.equal(result.status, 1);
      assert.match(result.stderr.toString(), /Invalid daily agent counts/);
    }
  });

  test(name + ' accepts zero changes and signals equal to changes', t => {
    const report = isolatedReport(t);
    for (const [count, expected] of [[0, 'N/A (no observed changes)'], [2, '2/2 changes']]) {
      const result = report(name, [[0, 0], [count, count], [0, 0]]);
      assert.equal(result.status, 0, result.stderr.toString());
      const suffix = name === 'partial' ? ' (partial, 2/3 days observed)' : '';
      assert.ok(result.stdout.toString().includes('Changes with a recorded agent signal: ' + expected + suffix + '\n'));
    }
  });
}

test('invalid daily minutes cannot certify zero', t => {
  const report = isolatedReport(t);
  const counts = [[0, 0], [0, 0], [0, 0]];
  const max = Number.MAX_VALUE;
  for (const name of ['complete', 'partial']) {
    for (const key of ['ciMinutes', 'unrelatedMinutes', 'retryMinutes']) {
      for (const values of [[5, -5, 0], [5, -1, 0], [0, null, 0], [0, '0', 0], [max, max, 0]]) {
        const result = report(name, counts, values.map(value => ({ [key]: value })));
        const context = name + ' ' + key + ' ' + JSON.stringify(values);
        assert.equal(result.stdout.length, 0, context);
        assert.equal(result.status, 1, context);
        assert.match(result.stderr.toString(), /Invalid daily minutes|Nonfinite minute total/, context);
      }
    }
  }
});

test('fractional minutes are summed across observed days', t => {
  const report = isolatedReport(t);
  const day = { ciMinutes: 0.75, unrelatedMinutes: 0.25, retryMinutes: 0.125 };
  for (const name of ['complete', 'partial']) {
    const result = report(name, [[0, 0], [0, 0], [0, 0]], [day, day, day]);
    assert.equal(result.status, 0, result.stderr.toString());
    const text = result.stdout.toString();
    const [ci, unrelated, retry] = name === 'complete' ? [2.25, 0.75, 0.375] : [1.5, 0.5, 0.25];
    assert.ok(text.includes('Observed CI minutes: ' + ci + ' min'));
    assert.ok(text.includes('Observed unrelated-test time: ' + unrelated + ' min'));
    assert.ok(text.includes('Observed flaky retry time: ' + retry + ' min'));
  }
});
