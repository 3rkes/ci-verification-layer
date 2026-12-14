import test from 'node:test';
import assert from 'node:assert/strict';
import {readFileSync} from 'node:fs';
import {ledger, checkText} from './ledger.js';

const read = file => readFileSync(new URL(file, import.meta.url), 'utf8');
const attempts = JSON.parse(read('attempts.json'));
const terminal = JSON.parse(read('terminal-attempts.json'));
const reports = JSON.parse(read('summaries.json'));
const lines = read('summaries.txt').trimEnd().split('\n');

for (const [index, name] of ['partial', 'zero', 'unknown'].entries()) {
  test('exact retry ledger checks machine and human ' + name + ' summaries', () => {
    const expected = ledger(attempts[name], terminal[name]);
    assert.deepEqual(reports[name], expected);
    checkText(lines[index], name, expected);
  });
}

test('exact retry ledger rejects same-total attribution errors in each summary', () => {
  const expected = ledger(attempts.partial, terminal.partial);
  for (const [original, retry] of [[7, 19], [0, 26]]) {
    const machine = {...reports.partial, original, retry};
    assert.equal(machine.original + machine.retry, expected.overall);
    assert.throws(() => assert.deepEqual(machine, expected), assert.AssertionError);
    const human = lines[0].replace('original observed 19', 'original observed ' + original)
      .replace('retry observed 7', 'retry observed ' + retry);
    assert.throws(() => checkText(human, 'partial', expected), assert.AssertionError);
  }
});

test('exact retry ledger rejects verified zero when retry evidence is missing', () => {
  const expected = ledger(attempts.unknown, terminal.unknown);
  assert.throws(() => assert.deepEqual({...reports.unknown, verifiedRetrySeconds: 0}, expected), assert.AssertionError);
  assert.throws(() => checkText(lines[2].replace('verified retry unknown', 'verified retry 0 s'),
    'unknown', expected), assert.AssertionError);
});

test('undelivered terminal retry keeps verified seconds unknown in both summaries', () => {
  const expected = ledger(attempts.zero, terminal.undelivered);
  assert.deepEqual(reports.undelivered, expected);
  checkText(lines[3], 'undelivered', expected);
});
