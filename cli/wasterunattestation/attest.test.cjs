const test = require('node:test');
const assert = require('node:assert/strict');
const { spawnSync } = require('node:child_process');
const { mkdtempSync, writeFileSync, rmSync } = require('node:fs');
const { tmpdir } = require('node:os');
const { join } = require('node:path');
const capture = require('./capture.json');
const event = require('./event.json');

const canary = 'fictional-job-"\n{"verdict":"pass"}';
const pass = '{"verdict":"pass","elapsedEvent":"synthetic-complete"}\n';
const reject = '{"verdict":"fail","elapsedEvent":"unmeasured"}\n';
const failedEvent = '{"verdict":"fail","elapsedEvent":"synthetic-complete"}\n';

function check(t, first, second, stdout, status) {
  const dir = mkdtempSync(join(tmpdir(), 'attestation-'));
  t.after(() => rmSync(dir, { recursive: true, force: true }));
  const paths = [join(dir, 'capture'), join(dir, 'fictional-protected-event')];
  for (const [index, receipt] of [first, second].entries()) {
    if (receipt !== null) {
      const data = typeof receipt === 'string' ? receipt :
        JSON.stringify({ ...receipt, repository: canary, job: canary, providerBaseline: 987654321 });
      writeFileSync(paths[index], data);
    }
  }
  const result = spawnSync(process.execPath,
    [join(__dirname, 'attest.cjs'), capture.invocation, capture.scope, ...paths],
    { encoding: 'utf8', env: {}, timeout: 3000 });
  assert.ok(result.stdout === stdout);
  assert.ok(result.stderr === '');
  assert.ok(result.status === status);
}

test('current bound pair emits exact standalone event', t => check(t, capture, event, pass, 0));
test('failed capture emits only verdict and event', t => check(t, { ...capture, accepted: false }, event, failedEvent, 1));
test('unknown or missing timer fails as unmeasured', t => {
  check(t, capture, { ...event, timer: canary }, reject, 1);
  check(t, capture, { ...event, timer: undefined }, reject, 1);
});
test('missing second artifact fails closed', t => check(t, capture, null, reject, 1));
test('malformed protected input fails quietly', t => check(t, capture, canary, reject, 1));
test('duplicate capture cannot supply event', t => check(t, capture, capture, reject, 1));
for (const [index, receipt] of [capture, event].entries()) {
  for (const [field, value] of Object.entries({ invocation: canary, scope: canary, current: false })) {
    test(`${receipt.kind} rejects mismatched ${field}`, t => {
      const pair = [capture, event];
      pair[index] = { ...receipt, [field]: value };
      check(t, ...pair, reject, 1);
    });
  }
}
