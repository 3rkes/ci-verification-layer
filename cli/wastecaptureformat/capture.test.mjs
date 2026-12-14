import assert from 'node:assert/strict';
import { spawnSync } from 'node:child_process';
import { mkdtempSync, readdirSync, readFileSync, rmSync, writeFileSync } from 'node:fs';
import { tmpdir } from 'node:os';
import { basename, dirname, join } from 'node:path';
import { fileURLToPath } from 'node:url';
import test from 'node:test';

function fixture(t) {
  const cwd = mkdtempSync(join(tmpdir(), 'capture-format-'));
  t.after(() => rmSync(cwd, { recursive: true, force: true }));
  const output = join(cwd, 'output');
  function invokeRaw(source) {
    writeFileSync(join(cwd, 'input.json'), source);
    const cli = fileURLToPath(new URL('./capture.mjs', import.meta.url));
    const result = spawnSync(process.execPath, [cli, 'input.json', output], {
      cwd, env: {}, encoding: 'utf8'
    });
    assert.ifError(result.error);
    return result;
  }
  return { cwd, output, invokeRaw, invoke: capture => invokeRaw(JSON.stringify(capture)) };
}

function rejected(result, reason) {
  assert.equal(result.status, 1);
  assert.equal(result.stdout, '');
  assert.equal(result.stderr, reason + '\n');
}

const future = { schemaVersion: 2, observedMinutes: 731, fullMinutes: 900 };

test('cold future capture stops before reporting totals or creating output', t => {
  const { cwd, invoke } = fixture(t);
  rejected(invoke(future), 'unsupported capture version');
  assert.deepEqual(readdirSync(cwd), ['input.json']);
  rejected(invoke({ ...future, observedMinutes: false }), 'unsupported capture version');
});

test('missing, invalid and type-drifted versions fail validation', t => {
  const { cwd, invoke } = fixture(t);
  for (const schemaVersion of [undefined, null, 0, 1.5, '1', true]) {
    rejected(invoke({ schemaVersion, observedMinutes: 7 }), 'invalid capture version');
  }
  assert.deepEqual(readdirSync(cwd), ['input.json']);
});

test('known captures get fresh readable pairs and future input preserves both', t => {
  const { invoke, output } = fixture(t);
  const runs = [];
  for (const minutes of [11, 19]) {
    const result = invoke({ schemaVersion: 1, observedMinutes: minutes });
    assert.equal(result.status, 0);
    assert.equal(result.stderr, '');
    const dir = result.stdout.trimEnd();
    assert.equal(dirname(dir), output);
    const invocation = basename(dir);
    assert.ok(!runs.some(run => run.dir === dir));
    assert.deepEqual(readdirSync(dir).sort(), ['report.json', 'report.txt']);
    const json = readFileSync(join(dir, 'report.json'), 'utf8');
    const text = readFileSync(join(dir, 'report.txt'), 'utf8');
    assert.deepEqual(JSON.parse(json), {
      scope: 'synthetic fixture', invocation, observedMinutes: minutes, fullMinutes: null
    });
    assert.equal(text, `synthetic fixture\n${invocation}\nObserved minutes: ${minutes}\nFull minutes: unknown\n`);
    runs.push({ dir, json, text });
  }
  rejected(invoke(future), 'unsupported capture version');
  assert.deepEqual(readdirSync(output).sort(), runs.map(run => basename(run.dir)).sort());
  for (const { dir, json, text } of runs) {
    assert.deepEqual(readdirSync(dir).sort(), ['report.json', 'report.txt']);
    assert.equal(readFileSync(join(dir, 'report.json'), 'utf8'), json);
    assert.equal(readFileSync(join(dir, 'report.txt'), 'utf8'), text);
  }
});

test('duplicate top-level versions in either order preserve cold and reused output', t => {
  const { cwd, output, invoke, invokeRaw } = fixture(t);
  const inputs = [
    '"schemaVersion":2,"schemaVersion":1',
    '"schemaVersion":1,"schemaVersion":2',
    '"schemaVersion":2,"schema\\u0056ersion":1',
    '"schema\\u0056ersion":1,"schemaVersion":2'
  ].map(fields => '{' + fields + ',"observedMinutes":7}');
  for (const input of inputs) {
    rejected(invokeRaw(input), 'ambiguous capture version');
    assert.deepEqual(readdirSync(cwd), ['input.json']);
  }

  const control = invoke({
    schemaVersion: 1, observedMinutes: 8,
    metadata: [{ schemaVersion: 2, note: '"} schemaVersion' }]
  });
  assert.equal(control.status, 0);
  assert.equal(control.stderr, '');
  const dir = control.stdout.trimEnd();
  const files = ['report.json', 'report.txt'];
  const original = files.map(name => readFileSync(join(dir, name)));
  for (const input of inputs) {
    rejected(invokeRaw(input), 'ambiguous capture version');
    assert.deepEqual(readdirSync(output), [basename(dir)]);
    assert.deepEqual(readdirSync(dir).sort(), files);
    assert.deepEqual(files.map(name => readFileSync(join(dir, name))), original);
  }
});
