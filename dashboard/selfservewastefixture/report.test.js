import test from 'node:test';
import assert from 'node:assert/strict';
import { spawnSync } from 'node:child_process';
import { fileURLToPath } from 'node:url';

function run(...args) {
  return spawnSync(process.execPath, ['--experimental-strip-types',
    fileURLToPath(new URL('./report.ts', import.meta.url)), ...args], { encoding: 'utf8' });
}

const cases = [
  ['complete', '4 / 4', '63 s (partial subtotal)', '2 / 4', 'USD 0.024 (partial subtotal)'],
  ['empty', '0 / 0', '0 s (total)', '0 / 0', 'USD 0.000 (total)'],
  ['partial', '1 / unknown', '61 s (partial subtotal)', '1 / 1', 'USD 0.016 (partial subtotal)'],
  ['unavailable', '0 / unknown', 'unknown', '0 / 0', 'unknown']
];
for (const [name, attempts, runtime, covered, cost] of cases) {
  test(name, () => {
    const result = run(name);
    assert.equal(result.status, 0, result.stderr);
    const lines = result.stdout.split('\n');
    for (const expected of [
      'Observed job attempts / window attempts: ' + attempts,
      'Observed runtime: ' + runtime,
      'Timed / observed attempts: ' + covered,
      'Priced / observed attempts: ' + covered,
      'Estimated runner cost: ' + cost
    ]) assert.ok(lines.includes(expected), expected);
    assert.equal(lines.filter(line => line.startsWith('History —')).length, 1);
  });
}
test('default report and invalid choice', () => {
  assert.equal(run().stdout.match(/^History —/gm)?.length, 4);
  const invalid = run('live');
  assert.equal(invalid.status, 2);
  assert.equal(invalid.stdout, '');
});
