import assert from 'node:assert/strict';
import test from 'node:test';
import { recordWindow } from './window.mjs';

const identity = { repository: 'fixture/repo', head: 'a'.repeat(40), runner: 'jest',
  branch: 'main', workflow: 'fixture-nightly' };
const target = { ...identity, start: 10, end: 20 };

test('rejects incomplete, inherited or computed target fields without evaluating getters', () => {
  let reads = 0;
  function* receipts() {
    assert.fail('Invalid targets must fail before iteration');
  }
  for (const field of Object.keys(target)) {
    const { [field]: value, ...rest } = target;
    const error = field === 'start' || field === 'end' ? RangeError : TypeError;
    const inherited = Object.assign(Object.create({ [field]: value }), rest);
    const computed = Object.defineProperty({ ...rest }, field, {
      get() {
        reads++;
        return value;
      },
    });
    for (const invalid of [rest, inherited, computed]) {
      assert.throws(() => recordWindow(invalid, receipts(), 20), error, field);
    }
  }
  assert.equal(reads, 0);
});

test('only the original identity and bounds count when configuration changes between receipts', () => {
  const configured = { ...target };
  const tick = { ...identity, kind: 'schedule', verified: true, started: 10, received: 20 };
  function* receipts() {
    yield { ...tick, attempt: 'A' };
    Object.assign(configured, { branch: 'other', start: 11, end: 21 });
    yield { ...tick, attempt: 'B', branch: 'other', started: 12, received: 15 };
    yield { ...tick, attempt: 'C' };
    yield { ...tick, attempt: 'D', started: 20 };
  }
  assert.deepEqual(recordWindow(configured, receipts(), 20),
    { status: 'ambiguous', attempts: ['A', 'C'], missedDeadline: true });
});
