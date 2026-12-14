import test from 'node:test';
import assert from 'node:assert/strict';
import { bindReceipt } from './correlation.js';

const receipt = Object.freeze({ invocation: 'run-A', scope: 'repo-A.window-1', kind: 'waste-report', mode: 'read-only-offline', jobs: 7 });
const text = 'invocation=run-A\nscope=repo-A.window-1\nkind=waste-report\nmode=read-only-offline\njobs=7\n';
const json = '{"invocation":"run-A","scope":"repo-A.window-1","kind":"waste-report","mode":"read-only-offline","jobs":7}\n';

function checkPair(left, right, expected) {
  const calls = { payload: 0, provider: 0, fallback: 0 };
  function forbidden(name) {
    calls[name]++;
    throw new Error(`Unexpected ${name} access`);
  }
  const runner = {
    receipt,
    text: left,
    json: right,
    get payload() { return forbidden('payload'); },
    get provider() { return forbidden('provider'); },
    get fallback() { return forbidden('fallback'); }
  };
  assert.equal(bindReceipt(runner.receipt)(runner), expected);
  assert.deepEqual(calls, { payload: 0, provider: 0, fallback: 0 });
}

test('accepts both canonical outputs for one offline receipt', () => checkPair(text, json, true));

for (const [field, original, other] of [
  ['mode', 'read-only-offline', 'read-only-online'],
  ['invocation', 'run-A', 'run-B'],
  ['scope', 'repo-A.window-1', 'repo-A.window-2'],
  ['kind', 'waste-report', 'shadow-report'],
  ['jobs', '7', '8']
]) {
  const otherText = text.replace(original, other);
  const otherJson = json.replace(original, other);
  test(`rejects different ${field} in text alone`, () => checkPair(otherText, json, false));
  test(`rejects different ${field} in JSON alone`, () => checkPair(text, otherJson, false));
  test(`rejects matching foreign outputs with different ${field}`, () => checkPair(otherText, otherJson, false));
}

test('requires explicit mode in each output', () => {
  checkPair(text.replace('mode=read-only-offline\n', ''), json, false);
  checkPair(text, json.replace('"mode":"read-only-offline",', ''), false);
});

test('requires both formats in their declared slots', () => {
  checkPair(json, text, false);
  checkPair(undefined, json, false);
  checkPair(text, undefined, false);
});

test('rejects missing or foreign mode on the receipt itself', () => {
  for (const mode of [undefined, '', 'read-only-online']) {
    assert.throws(() => bindReceipt({ ...receipt, mode }), TypeError);
  }
});

test('later receipt edits cannot rebind an invocation', () => {
  const mutable = { ...receipt };
  const matches = bindReceipt(mutable);
  mutable.invocation = 'run-B';
  assert.equal(matches({ text, json }), true);
  assert.equal(matches({ text: text.replace('run-A', 'run-B'), json: json.replace('run-A', 'run-B') }), false);
});

test('rejects missing, multiline or oversized correlation identifiers', () => {
  for (const field of ['invocation', 'scope']) {
    for (const value of ['', 'run-A\n', 'repo-A\r\n', 'a'.repeat(65)]) {
      assert.throws(() => bindReceipt({ ...receipt, [field]: value }), TypeError);
    }
  }
});
