const { test } = require('node:test');
const assert = require('node:assert/strict');
const { spawnSync } = require('node:child_process');

const specimen = '{"observed":0} \t\r\n';
for (const [name, suffix, status, output] of [
  ['synthetic object with JSON whitespace', '', 0, specimen],
  ['synthetic trailing second value', 'false', 1, ''],
  ['synthetic standalone trailing comma', ',', 1, ''],
]) {
  test(name, () => {
    const result = spawnSync(process.execPath, [require.resolve('./guard.cjs')], {
      input: specimen + suffix,
      encoding: 'utf8',
    });
    assert.equal(result.status, status);
    assert.equal(result.stdout, output);
  });
}
