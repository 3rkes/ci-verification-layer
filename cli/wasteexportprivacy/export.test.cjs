const assert = require('node:assert/strict');
const { spawnSync } = require('node:child_process');
const path = require('node:path');
const test = require('node:test');

const actor = 'Paper Badger';
const commitText = 'Paint the cardboard moon';
const rawLogUrl = 'https://paper-moon.invalid/paint';
const header = 'lavender bookmark';
const record = {
  actor, commitText, rawLogUrl, headers: { 'X-Paper-Color': header },
  jobs: [{ durationSeconds: 7, detail: { actor } }, { durationSeconds: 18 }],
  jobCount: header, totalSeconds: commitText,
};

function verify(format, input, status, stdout, stderr) {
  const child = spawnSync(process.execPath, [path.join(__dirname, 'export.cjs'), format], {
    env: {}, input, encoding: 'utf8', timeout: 3000,
  });
  assert.ok(child.status === status, 'unexpected process status');
  for (const marker of [actor, commitText, rawLogUrl, header]) {
    assert.ok(!child.stdout.includes(marker) && !child.stderr.includes(marker), 'fixture metadata leaked');
  }
  // Compare booleans so failures cannot render either captured stream.
  assert.ok(child.stdout === stdout, 'unexpected artifact bytes');
  assert.ok(child.stderr === stderr, 'unexpected diagnostic bytes');
}

for (const format of ['text', 'json']) {
  test(`${format} exports only derived counts and duration`, () => {
    const expected = format === 'json' ? '{"jobCount":2,"totalSeconds":25}\n' : 'Jobs: 2\nTotal seconds: 25\n';
    verify(format, JSON.stringify(record), 0, expected, '');
  });

  test(`${format} rejects missing, malformed and mistyped input without partial output`, () => {
    const badJob = durationSeconds => JSON.stringify({
      ...record, jobs: [...record.jobs, { durationSeconds }],
    });
    for (const input of ['', JSON.stringify(record).slice(0, -1), '{}',
      badJob(header), badJob({ actor }), badJob(-1), badJob(Number.MAX_SAFE_INTEGER)]) {
      verify(format, input, 1, '', 'Invalid fixture input.\n');
    }
  });
}
