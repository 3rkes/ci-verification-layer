const { test } = require('node:test');
const assert = require('node:assert/strict');
const { spawnSync } = require('node:child_process');

const projection = '"coverage":"partial"';
const envelope = (fields) =>
  `{"version":"synthetic-v1","projection":{${fields}},"verification":{"coverage":"partial"}}`;

const cases = [
  ['canonical partial coverage', projection, null],
  ['contradictory duplicate ending partial', '"coverage":"complete","coverage":"partial"', 'duplicate field: coverage'],
  ['contradictory duplicate ending complete', '"coverage":"partial","coverage":"complete"', 'duplicate field: coverage'],
  ['agreeing duplicate', '"coverage":"partial","coverage":"partial"', 'duplicate field: coverage'],
  ['escaped duplicate', String.raw`"coverage":"partial","co\u0076erage":"partial"`, 'duplicate field: coverage'],
  ['mixed-case alias alone', '"Coverage":"partial"', 'invalid projection fields'],
  ['mixed-case alias alongside canonical', '"coverage":"partial","Coverage":"complete"', 'invalid projection fields'],
];

for (const [name, fields, error] of cases) {
  test(`synthetic: ${name}`, () => {
    const run = spawnSync('python3', ['-I', '-B', 'guard.py'], {
      cwd: __dirname, encoding: 'utf8', input: envelope(fields)
    });
    if (run.error) throw run.error;
    assert.equal(run.status, error === null ? 0 : 1);
    assert.equal(run.stdout, error === null ? 'Synthetic coverage: partial\n' : '');
    assert.equal(run.stderr, error === null ? '' : error + '\n');
  });
}
