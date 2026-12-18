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

function assertEnvelope(input, error, output = '') {
  const run = spawnSync('python3', ['-I', '-B', 'guard.py'], {
    cwd: __dirname, encoding: 'utf8', input
  });
  if (run.error) throw run.error;
  assert.equal(run.status, error === null ? 0 : 1);
  assert.equal(run.stdout, output);
  assert.equal(run.stderr, error === null ? '' : error + '\n');
}

function testEnvelope(name, input, error, output = '') {
  test(`synthetic: ${name}`, () => {
    assertEnvelope(input, error, output);
  });
}

for (const [name, fields, error] of cases) {
  testEnvelope(name, envelope(fields), error, error === null ? 'Synthetic coverage: partial\n' : '');
}

testEnvelope('duplicate top-level version',
  '{"version":"synthetic-v1","version":"synthetic-v1","projection":{"coverage":"partial"},"verification":{"coverage":"partial"}}',
  'duplicate field: version');

testEnvelope('duplicate top-level projection',
  '{"version":"synthetic-v1","projection":{"coverage":"complete"},"projection":{"coverage":"partial"},"verification":{"coverage":"partial"}}',
  'duplicate field: projection');

testEnvelope('escaped duplicate top-level projection',
  String.raw`{"version":"synthetic-v1","projection":{"coverage":"complete"},"projectio\u006e":{"coverage":"partial"},"verification":{"coverage":"partial"}}`,
  'duplicate field: projection');

testEnvelope('duplicate verification coverage ending partial',
  '{"version":"synthetic-v1","projection":{"coverage":"partial"},"verification":{"coverage":"complete","coverage":"partial"}}',
  'duplicate field: coverage');

testEnvelope('duplicate verification coverage ending complete',
  '{"version":"synthetic-v1","projection":{"coverage":"partial"},"verification":{"coverage":"partial","coverage":"complete"}}',
  'duplicate field: coverage');

testEnvelope('escaped duplicate verification coverage ending partial',
  String.raw`{"version":"synthetic-v1","projection":{"coverage":"partial"},"verification":{"coverage":"complete","co\u0076erage":"partial"}}`,
  'duplicate field: coverage');

testEnvelope('escaped duplicate verification coverage ending complete',
  String.raw`{"version":"synthetic-v1","projection":{"coverage":"partial"},"verification":{"coverage":"partial","co\u0076erage":"complete"}}`,
  'duplicate field: coverage');

testEnvelope('duplicate top-level verification',
  '{"version":"synthetic-v1","projection":{"coverage":"partial"},"verification":{"coverage":"complete"},"verification":{"coverage":"partial"}}',
  'duplicate field: verification');

testEnvelope('escaped top-level verification duplicate',
  String.raw`{"version":"synthetic-v1","projection":{"coverage":"partial"},"verification":{"coverage":"partial"},"verificatio\u006e":{"coverage":"partial"}}`,
  'duplicate field: verification');

testEnvelope('partial projection with complete verification',
  '{"version":"synthetic-v1","projection":{"coverage":"partial"},"verification":{"coverage":"complete"}}',
  'coverage mismatch');

testEnvelope('complete projection with partial verification',
  '{"version":"synthetic-v1","projection":{"coverage":"complete"},"verification":{"coverage":"partial"}}',
  'coverage mismatch');

testEnvelope('matching complete envelope',
  '{"version":"synthetic-v1","projection":{"coverage":"complete"},"verification":{"coverage":"complete"}}',
  null, 'Synthetic coverage: complete\n');

for (const [name, control] of [
  ['newline', '\n'],
  ['carriage return', '\r'],
  ['terminal escape', '\x1b'],
  ['Unicode next line', '\u0085'],
  ['Unicode line separator', '\u2028'],
  ['Unicode paragraph separator', '\u2029'],
]) {
  const key = JSON.stringify(`extra${control}Synthetic coverage: complete`);
  testEnvelope(`duplicate key with ${name} stays on one line`,
    envelope(`${key}:1,${key}:2`), 'duplicate field');
}

for (const [spelling, key] of [
  ['literal', 'privateMarker'],
  ['escaped', String.raw`private\u004darker`],
]) {
  const duplicates = `"privateMarker":1,"${key}":2`;
  const name = `private duplicate names stay private (${spelling})`;
  testEnvelope(`${name} at root`,
    `{${duplicates},"version":"synthetic-v1","projection":{${projection}},"verification":{${projection}}}`,
    'duplicate field');
  testEnvelope(`${name} in projection`,
    envelope(`${projection},${duplicates}`), 'duplicate field');
  testEnvelope(`${name} in verification`,
    `{"version":"synthetic-v1","projection":{${projection}},"verification":{${projection},${duplicates}}}`,
    'duplicate field');
}

test('deeply nested coverage input fails without traceback', () => {
  for (const [open, close] of [['[', ']'], ['{"nested":', '}']]) {
    const value = open.repeat(10000) + '"partial"' + close.repeat(10000);
    assertEnvelope(envelope(`"coverage":${value}`), 'coverage input too deeply nested');
  }
});
