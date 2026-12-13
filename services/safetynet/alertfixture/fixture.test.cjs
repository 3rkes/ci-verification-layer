const assert = require('node:assert/strict');
const { execFileSync } = require('node:child_process');
const { readFileSync } = require('node:fs');
const { join } = require('node:path');
const test = require('node:test');

test('fixture stdout matches all safety-net alert golden bytes', () => {
  const actual = execFileSync('python3', [join(__dirname, 'fixture.py')]);
  const expected = readFileSync(join(__dirname, 'expected.jsonl'));
  assert.deepEqual(actual, expected);
});
