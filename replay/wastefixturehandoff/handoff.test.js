import assert from 'node:assert/strict';
import { createHash } from 'node:crypto';
import { readFileSync } from 'node:fs';
import test from 'node:test';
import { replay } from '../replay.js';

function read(name) {
  return readFileSync(new URL(name, import.meta.url));
}

const manifest = JSON.parse(read('manifest.json'));
const input = name => read(name + '-input.json');
const output = name => read(name + '-output.json');

function verify(name, source, report, evidence = manifest) {
  const pins = evidence.views[name];
  for (const [kind, bytes] of [['input', source], ['output', report]]) {
    assert.equal(createHash('sha256').update(bytes).digest('hex'), pins[kind], kind + ' revision');
  }
  const observations = replay(JSON.parse(source));
  assert.deepEqual(observations, JSON.parse(report), 'handwritten report mismatch');
  assert.equal(evidence.provider_cohort, 'unverified', 'unsupported provider coverage');
  return observations;
}

for (const name of ['alpha', 'beta']) {
  test(name + ' reproduces the pinned report including the failure before retry', () => {
    const report = verify(name, input(name), output(name));
    assert.equal(report.before.misses[0].observation_id, 'first');
  });
}

test('rejects a different input with the same replay subtotal', () => {
  const subtotal = name => replay(JSON.parse(input(name))).before.estimated_saved_ms;
  assert.equal(subtotal('alpha'), subtotal('beta'));
  assert.throws(() => verify('alpha', input('beta'), output('alpha')), /input revision/);
});

test('rejects a different output with the same reported subtotal', () => {
  assert.equal(JSON.parse(output('alpha')).before.estimated_saved_ms,
    JSON.parse(output('beta')).before.estimated_saved_ms);
  assert.throws(() => verify('alpha', input('alpha'), output('beta')), /output revision/);
});

test('rejects independently pinned but mismatched input and report', () => {
  const changed = structuredClone(manifest);
  changed.views.alpha.output = manifest.views.beta.output;
  assert.throws(() => verify('alpha', input('alpha'), output('beta'), changed), /handwritten report mismatch/);
});

test('reproducible artifacts cannot establish a complete provider cohort', () => {
  const changed = { ...manifest, provider_cohort: 'complete' };
  assert.throws(() => verify('alpha', input('alpha'), output('alpha'), changed), /unsupported provider coverage/);
});
