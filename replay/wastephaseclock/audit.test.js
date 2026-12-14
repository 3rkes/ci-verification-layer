import test from 'node:test';
import assert from 'node:assert/strict';
import { readFileSync } from 'node:fs';
import { auditReceipt } from './audit.js';

const fixture = () => JSON.parse(readFileSync(new URL('./fixture.json', import.meta.url)));

test('899.999s passes only the synthetic audit with separate connection setup', () => {
  assert.deepEqual(auditReceipt(fixture()), {
    scope: 'synthetic-only', connectionSetupMs: 1200000, invocationElapsedMs: 899999, passed: true,
  });
});

test('exact 900.000s at end fails with both outputs already durable', () => {
  const receipt = fixture();
  receipt.phases[4].atMs++;
  assert.equal(auditReceipt(receipt).reason, 'deadline reached');
});

test('a late second format fails in either output order', () => {
  for (const reverse of [false, true]) {
    const receipt = fixture();
    const [first, second, end] = receipt.phases.slice(2);
    if (reverse) [first.name, second.name] = [second.name, first.name];
    assert.equal(auditReceipt(receipt).passed, true);
    second.atMs += 2;
    assert.equal(auditReceipt(receipt).reason, 'invalid phase time');
    end.atMs = second.atMs;
    assert.equal(auditReceipt(receipt).reason, 'deadline reached');
  }
});

test('each phase requires its own matching invocation identity', () => {
  for (let index = 0; index < 5; index++) {
    const receipt = fixture();
    receipt.phases[index].invocationId = 'other';
    assert.equal(auditReceipt(receipt).passed, false);
    delete receipt.phases[index].invocationId;
    assert.equal(auditReceipt(receipt).passed, false);
  }
});

test('absent start and missing or substituted bound phases fail', () => {
  for (let index = 0; index < 5; index++) {
    const receipt = fixture();
    receipt.phases[index].name = 'prepared';
    assert.equal(auditReceipt(receipt).passed, false);
    receipt.phases.splice(index, 1);
    assert.equal(auditReceipt(receipt).passed, false);
  }
  const receipt = fixture();
  receipt.phases[3].name = receipt.phases[2].name;
  assert.equal(auditReceipt(receipt).passed, false);
});

test('backward and fractional timestamps fail', () => {
  const receipt = fixture();
  receipt.phases[1].atMs = receipt.phases[0].atMs - 1;
  assert.equal(auditReceipt(receipt).passed, false);
  receipt.phases[1].atMs += 1.5;
  assert.equal(auditReceipt(receipt).passed, false);
});
