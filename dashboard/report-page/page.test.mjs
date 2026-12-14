import assert from 'node:assert/strict';
import { spawnSync } from 'node:child_process';
import { fileURLToPath } from 'node:url';
import test from 'node:test';
import cases from '../testdata/waste-report/cases.json' with { type: 'json' };

const page = fileURLToPath(new URL('./page.ts', import.meta.url));
for (const [name, { expected }] of Object.entries(cases)) {
  test(name, () => {
    const result = spawnSync(process.execPath, ['--experimental-strip-types', page, name], { encoding: 'utf8' });
    assert.equal(result.status, 0, result.stderr);
    assert.match(result.stdout, /<h1>CI waste report<\/h1>/);
    assert.match(result.stdout, /Synthetic fixture/);
    const groups = [...result.stdout.matchAll(/<h3>(.*?)<\/h3><dl>(.*?)<\/dl>/gs)]
      .map(([, title, rows]) => [title, [...rows.matchAll(/<dt>(.*?)<\/dt><dd>(.*?)<\/dd>/gs)]
        .map(([, label, value]) => [label, value])]);
    assert.deepEqual(groups, [
      ['Observed', [
        ['CI minutes', expected.measured_ci],
        ['Unrelated-test minutes', expected.unrelated_tests],
        ['Agent-written changes', expected.agent_share],
        ['Flaky retry time', expected.flaky_time],
        ['Flaky tests', expected.flaky_tests?.join(', ') ?? 'Unknown']
      ].map(([label, value]) => [label, value || 'None recorded'])],
      ['Estimated', [
        ['CI cost', expected.estimated_cost],
        ['Potential savings', expected.estimated_savings]
      ]]
    ]);
  });
}

test('unknown fixture fails without rendering a report', () => {
  const result = spawnSync(process.execPath, ['--experimental-strip-types', page, '__proto__'], { encoding: 'utf8' });
  assert.equal(result.status, 1);
  assert.equal(result.stdout, '');
  assert.match(result.stderr, /Choose a fixture/);
});
