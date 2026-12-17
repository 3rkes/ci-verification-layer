import assert from 'node:assert/strict';
import { spawnSync } from 'node:child_process';
import { existsSync, mkdtempSync, readFileSync, rmSync, writeFileSync } from 'node:fs';
import { tmpdir } from 'node:os';
import { join } from 'node:path';
import test from 'node:test';
import { fileURLToPath } from 'node:url';

const entry = fileURLToPath(new URL('./dry-run.mjs', import.meta.url));
const scope = {
  repository: 'synthetic/example',
  fromInclusive: '2026-01-01T00:00:00Z',
  untilExclusive: '2026-01-02T00:00:00Z',
};
function run(t, scenario, expectedCode, oldJson) {
  const cwd = mkdtempSync(join(tmpdir(), 'synthetic-report-'));
  t.after(() => rmSync(cwd, { recursive: true, force: true }));
  if (oldJson) writeFileSync(join(cwd, 'report.json'), oldJson, { flag: 'wx' });
  const child = spawnSync(process.execPath, [entry, scenario], { cwd, env: {}, encoding: 'utf8' });
  assert.equal(child.status, expectedCode, child.stderr);
  const result = JSON.parse(child.stdout);
  assert.deepEqual(result.scope, scope);
  assert.equal(result.knownSubtotalMinutes, 7);
  assert.equal(result.fullTotalMinutes, null);
  assert.equal(result.real15MinuteCriterion, 'unmeasured/unverified');
  return { result, cwd };
}

test('cold invocation completes both fake outputs in 47 synthetic seconds', t => {
  const { result, cwd } = run(t, 'complete', 0);
  assert.equal(result.status, 'synthetic-complete');
  assert.equal(result.syntheticElapsedSeconds, 47);
  const lines = readFileSync(join(cwd, 'report.txt'), 'utf8').split('\n');
  const json = JSON.parse(readFileSync(join(cwd, 'report.json'), 'utf8'));
  for (const [key, value] of Object.entries({ ...scope, invocation: result.invocation, kind: 'text', tick: 147 })) {
    assert.ok(lines.includes(key + '=' + value));
  }
  assert.deepEqual(json.receipt, { ...scope, invocation: result.invocation, kind: 'json', tick: 124, status: 'written' });
});

for (const scenario of ['pending-json', 'missing-json', 'old-json', 'old-pair',
  'wrong-repository', 'wrong-window', 'wrong-kind', 'before-start']) {
  test(scenario + ' leaves the dry run incomplete', t => {
    const { result, cwd } = run(t, scenario, 1);
    assert.equal(result.status, 'incomplete');
    assert.equal(result.syntheticElapsedSeconds, null);
    assert.equal(existsSync(join(cwd, 'report.json')), !['pending-json', 'missing-json'].includes(scenario));
    if (scenario === 'wrong-window') {
      const { receipt } = JSON.parse(readFileSync(join(cwd, 'report.json'), 'utf8'));
      assert.deepEqual(receipt, {
        ...scope, untilExclusive: '2026-01-03T00:00:00Z',
        invocation: result.invocation, kind: 'json', tick: 124, status: 'written',
      });
    }
    if (scenario === 'old-json') {
      const { receipt } = JSON.parse(readFileSync(join(cwd, 'report.json'), 'utf8'));
      assert.deepEqual(receipt, { ...scope, invocation: 'historical', kind: 'json', tick: 124, status: 'written' });
      assert.notEqual(receipt.invocation, result.invocation);
    }
  });
}

test('preexisting JSON survives a failed exclusive write after current text succeeds', t => {
  const prior = run(t, 'complete', 0);
  const oldJson = readFileSync(join(prior.cwd, 'report.json'));
  const { result, cwd } = run(t, 'complete', 1, oldJson);
  assert.notEqual(result.invocation, prior.result.invocation);
  assert.equal(result.status, 'incomplete');
  assert.equal(result.error, 'EEXIST');
  assert.equal(result.syntheticElapsedSeconds, null);
  const lines = readFileSync(join(cwd, 'report.txt'), 'utf8').split('\n');
  assert.ok(lines.includes('invocation=' + result.invocation));
  assert.ok(lines.includes('status=written'));
  assert.deepEqual(readFileSync(join(cwd, 'report.json')), oldJson);
});

for (const [scenario, jsonTick, staleText] of [
  ['json-last', 163, false],
  ['equal-ticks', 147, false],
  ['old-text', 124, true],
]) {
  test(scenario + ' checks both persisted receipts before reporting elapsed', t => {
    const { result, cwd } = run(t, scenario, staleText ? 1 : 0);
    const text = readFileSync(join(cwd, 'report.txt'), 'utf8');
    const json = JSON.parse(readFileSync(join(cwd, 'report.json'), 'utf8'));
    const textTick = 147;
    const textInvocation = staleText ? 'historical' : result.invocation;
    if (staleText) assert.notEqual(textInvocation, result.invocation);
    assert.deepEqual(text.split('\n'), [
      'Synthetic waste report',
      ...Object.entries(scope).map(([key, value]) => key + '=' + value),
      'invocation=' + textInvocation, 'kind=text', 'tick=' + textTick, 'status=written',
      'knownSubtotalMinutes=7', 'fullTotalMinutes=unknown', '',
    ]);
    assert.deepEqual(json, {
      scope, knownSubtotalMinutes: 7, fullTotalMinutes: null,
      receipt: { ...scope, invocation: result.invocation, kind: 'json', tick: jsonTick, status: 'written' },
    });
    assert.equal(result.status, staleText ? 'incomplete' : 'synthetic-complete');
    assert.equal(result.syntheticElapsedSeconds, staleText ? null : Math.max(textTick, jsonTick) - 100);
  });
}
