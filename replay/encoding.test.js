import assert from 'node:assert/strict';
import { spawnSync } from 'node:child_process';
import { mkdtempSync, rmSync, writeFileSync } from 'node:fs';
import { tmpdir } from 'node:os';
import { join } from 'node:path';
import test from 'node:test';
import { fileURLToPath } from 'node:url';

const cli = fileURLToPath(new URL('./replay.js', import.meta.url));

function run(run_id, test_id) {
  return {
    pr: '1', run_id, complete: true, suite: [test_id],
    results: [{ test_id, observation_id: '1', outcome: 'failed', flaky: false, duration_ms: 1 }],
    before: [{ test_id, action: 'run' }],
    after: [{ test_id, action: 'run' }],
  };
}

function invoke(t, bytes) {
  const dir = mkdtempSync(join(tmpdir(), 'replay-encoding-'));
  t.after(() => rmSync(dir, { recursive: true, force: true }));
  const path = join(dir, 'history.json');
  writeFileSync(path, bytes);
  return spawnSync(process.execPath, [cli, path], { encoding: 'utf8' });
}

test('CLI rejects distinct malformed UTF-8 IDs in the first or a later run', t => {
  for (const prefix of [[], [run('1', 'valid')]]) {
    const bytes = Buffer.from(JSON.stringify({ version: 1, runs: [...prefix, run('2', 'test@')] }));
    // Replacement decoding would make suite, result and both decisions agree.
    let invalid = 0x80;
    for (let i = bytes.indexOf('@'); i !== -1; i = bytes.indexOf('@', i + 1)) {
      bytes[i] = invalid++;
    }
    assert.equal(invalid, 0x84);
    const result = invoke(t, bytes);
    assert.equal(result.status, 2, result.stderr);
    assert.equal(result.stdout, '');
    assert.match(result.stderr, /Invalid replay evidence: .*utf-?8/i);
  }
});

test('CLI preserves literal U+FFFD in valid UTF-8 IDs with and without a new miss', t => {
  const record = run('1', 'test\uFFFD');
  const history = { version: 1, runs: [record] };
  const clean = invoke(t, JSON.stringify(history));
  assert.equal(clean.status, 0, clean.stderr);
  assert.deepEqual(JSON.parse(clean.stdout).new_misses, []);

  record.after[0] = { test_id: record.suite[0], action: 'skip', reason: 'synthetic' };
  const missed = invoke(t, JSON.stringify(history));
  assert.equal(missed.status, 1, missed.stderr);
  assert.equal(JSON.parse(missed.stdout).new_misses[0].test_id, record.suite[0]);
});
