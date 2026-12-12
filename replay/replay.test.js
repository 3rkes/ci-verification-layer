import assert from 'node:assert/strict';
import { spawnSync } from 'node:child_process';
import { mkdtempSync, readFileSync, rmSync, writeFileSync } from 'node:fs';
import { tmpdir } from 'node:os';
import { join } from 'node:path';
import { fileURLToPath } from 'node:url';
import test from 'node:test';
import { replay } from './replay.js';

const fixture = fileURLToPath(new URL('./fixtures/history.json', import.meta.url));
const cli = fileURLToPath(new URL('./replay.js', import.meta.url));
const history = () => JSON.parse(readFileSync(fixture, 'utf8'));
const run = path => spawnSync(process.execPath, [cli, path], { encoding: 'utf8' });

test('CI replays the stored history through the CLI', () => {
  const result = run(fixture);
  assert.equal(result.status, 0, result.stderr);
  console.log(result.stdout);
  const { before, after, new_misses } = JSON.parse(result.stdout);
  for (const [side, minutes, skips] of [[before, 1.5, 2], [after, 2.5, 3]]) {
    assert.equal(side.estimated_minutes_saved, minutes);
    assert.equal(side.skipped_tests, skips);
    assert.equal(side.miss_count, 2);
    assert.deepEqual(side.misses.map(m => [m.test_id, m.observation_id, m.flaky]),
      [['cache', '1', true], ['cache', '2', true]]);
    assert.ok(side.skips.every(skip => skip.reason === 'No recorded coverage of changed files'));
  }
  assert.deepEqual(new_misses, []);
});

test('CLI flags new misses even when total stays flat and rejects incomplete evidence', t => {
  const dir = mkdtempSync(join(tmpdir(), 'replay-'));
  t.after(() => rmSync(dir, { recursive: true, force: true }));
  const path = join(dir, 'history.json');
  const data = history();
  const record = data.runs[0];
  record.results.push({ ...record.results.at(-1), observation_id: 'retry' });
  record.after = record.before.map(d => d.test_id === 'parser'
    ? { ...d, action: 'skip', reason: 'changed rule' } : { test_id: d.test_id, action: 'run' });
  writeFileSync(path, JSON.stringify(data));
  const result = run(path);
  assert.equal(result.status, 1);
  assert.match(result.stderr, /2 new miss/);
  const report = JSON.parse(result.stdout);
  assert.equal(report.before.miss_count, report.after.miss_count);
  assert.deepEqual(report.new_misses.map(m => m.observation_id), ['4', 'retry']);
  record.complete = false;
  for (const invalid of [JSON.stringify(data), '{"version":0,"version":1,"runs":[]}']) {
    writeFileSync(path, invalid);
    const rejected = run(path);
    assert.equal(rejected.status, 2);
    assert.equal(rejected.stdout, '');
    assert.match(rejected.stderr, /incomplete full run|duplicate field/);
  }
});

test('inconsistent reports and missing decision evidence fail closed', () => {
  for (const corrupt of [
    r => r.after.pop(), r => r.before.push(r.before[0]),
    r => delete r.before[0].reason, r => r.results.pop(),
    r => r.results.push(r.results[0]), r => r.results[0].outcome = 'unknown',
    r => delete r.results[0].flaky, r => r.results[0].duration_ms = -1,
    r => r.suite.pop(), r => r.suite = [], r => delete r.run_id,
  ]) {
    const data = history();
    corrupt(data.runs[0]);
    assert.throws(() => replay(data));
  }
  const data = history();
  data.runs.push(data.runs[0]);
  assert.throws(() => replay(data), /duplicate/);
});
