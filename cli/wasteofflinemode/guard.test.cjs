'use strict';
const test = require('node:test');
const assert = require('node:assert/strict');
const fs = require('node:fs');
const os = require('node:os');
const path = require('node:path');
const { spawnSync } = require('node:child_process');
const cases = [
  ['explicit local with inert provider config', ['--local', 'synthetic.json'], true],
  ['omitted source', [], false],
  ['mixed local and provider', ['--local', 'synthetic.json', '--provider', 'inert'], false],
  ['contradictory duplicate local sources', ['--local', 'synthetic.json', '--local', 'other'], false],
  ['provider alone', ['--provider', 'inert'], false],
  ['arbitrary local path', ['--local', 'credentials'], false]
];
for (const [name, args, valid] of cases) {
  test(name, t => {
    const cwd = fs.mkdtempSync(path.join(os.tmpdir(), 'offline-'));
    t.after(() => fs.rmSync(cwd, { recursive: true, force: true }));
    const credentials = path.join(cwd, 'credentials');
    fs.writeFileSync(credentials, 'INERT-CONFIG-SENTINEL');
    const result = spawnSync(process.execPath, [
      '--require', path.join(__dirname, 'probe.cjs'), path.join(__dirname, 'cli.cjs'), ...args
    ], {
      cwd, encoding: 'utf8', timeout: 3000,
      env: { AWS_SHARED_CREDENTIALS_FILE: credentials, AWS_PROFILE: 'INERT-ENV-SENTINEL' }
    });
    assert.ifError(result.error);
    assert.equal(result.status, valid ? 0 : 2);
    assert.equal(result.stdout, valid ? '{"source":"synthetic","runs":0}\n' : '');
    assert.equal(result.stderr, valid ? '' : 'Expected --local synthetic.json\n');
    assert.deepEqual(fs.readdirSync(cwd).sort(), valid ? ['credentials', 'loads'] : ['credentials']);
    assert.equal(fs.readFileSync(credentials, 'utf8'), 'INERT-CONFIG-SENTINEL');
    if (valid) assert.equal(fs.readFileSync(path.join(cwd, 'loads'), 'utf8'), 'fixture\n');
  });
}
