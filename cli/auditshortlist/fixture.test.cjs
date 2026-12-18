'use strict';

const test = require('node:test');
const assert = require('node:assert/strict');
const { screen, ledger } = require('./index.cjs');

const bot = { kind: 'bot', key: 'A000001' };
const app = { kind: 'app', key: 'A000002' };
function row(n, fields = {}) {
  return { id: `S${String(n).padStart(6, '0')}`, repo: 'R000001', eligibility: 'qualify', actors: [bot], ...fields };
}

test('qualification precedes deterministic repository deduplication', () => {
  const rows = [row(4), row(2, { eligibility: 'defer' }), row(3), row(1, { eligibility: 'exclude' }), row(5, { repo: 'R000002', actors: [app] })];
  const result = screen(rows);
  assert.deepEqual(result, screen(rows));
  assert.deepEqual(result, screen([...rows].reverse()));
  assert.deepEqual(result.map(r => [r.id, r.included, r.reason, r.duplicateOf]), [
    ['S000001', false, 'below_minimum', null],
    ['S000002', false, 'uncertain_counts', null],
    ['S000003', true, 'qualified', null],
    ['S000004', false, 'duplicate', 'S000003'],
    ['S000005', true, 'qualified', null]
  ]);
});

test('branch clues never supply missing identity or override conflict', () => {
  for (const actors of [undefined, null, [], [null], [{ kind: 'human' }], [{ kind: 'bot' }], [bot, {}]]) {
    const [r] = screen([row(1, { actors, branchMatch: true })]);
    assert.deepEqual([r.evidence, r.branchMatch, r.included, r.reason], ['unknown', true, false, 'unattributed']);
  }
  for (const actors of [[bot, app], [bot, { kind: 'human' }], [bot, { ...bot, key: 'A000003' }], [bot, { ...bot, kind: 'app' }]]) {
    const [r] = screen([row(1, { actors, branchMatch: true })]);
    assert.equal(r.reason, 'conflicting_evidence');
    assert.equal(r.included, false);
    assert.deepEqual([r], screen([row(1, { actors: [...actors].reverse(), branchMatch: true })]));
  }
  for (const actor of [bot, app]) {
    const [r] = screen([row(1, { actors: [actor, actor], branchMatch: false })]);
    assert.deepEqual([r.evidence, r.included, r.branchMatch], [actor.kind, true, false]);
  }
});

test('first use charges incomplete attempts and retries never refund or double charge', () => {
  const budget = ledger(2);
  screen([row(1)]);
  assert.equal(budget.snapshot().used, 0);
  assert.equal(budget.begin('R000002'), 'first_use');
  assert.equal(budget.begin('R000002'), 'repeat');
  assert.equal(budget.begin('R000001'), 'first_use');
  budget.complete('R000001');
  assert.equal(budget.begin('R000003'), 'blocked');
  assert.equal(budget.begin('R000001'), 'repeat');
  assert.deepEqual(budget.snapshot(), { used: 2, remaining: 0, repositories: [
    { repo: 'R000002', complete: false }, { repo: 'R000001', complete: true }
  ] });
  assert.throws(() => budget.complete('R000003'), /^Error: INVALID_INPUT$/);
  assert.equal(ledger(0).begin('R000001'), 'blocked');
  assert.throws(() => ledger(-1), /^Error: INVALID_INPUT$/);
});

test('allowlisted outputs and fixed diagnostics discard response text and unsupported estimates', () => {
  const raw = {
    login: 'invented-person', branchMatch: 'invented-branch', message: 'invented-commit',
    detail: 'invented-response', actors: [{ ...app, login: 'invented-actor' }],
    runner: 'invented-runner', ciWait: 80, billedDollars: 10, humanWait: 80
  };
  const result = screen([row(1, raw)]);
  assert.deepEqual(result, [{ id: 'S000001', repo: 'R000001', included: true, reason: 'qualified', duplicateOf: null, evidence: 'app', branchMatch: null, billedDollars: null, humanWait: null }]);
  const budget = ledger(1);
  for (const call of [
    () => screen([row(1), row(1, raw)]),
    () => screen([row(1, { id: raw.login })]),
    () => screen([row(1, { eligibility: raw.message })]),
    () => budget.begin(raw.branchMatch),
    () => budget.complete(raw.detail)
  ]) {
    assert.throws(call, error => {
      assert.equal(error.message, 'INVALID_INPUT');
      assert.doesNotMatch(String(error) + JSON.stringify(error), /invented-/);
      return true;
    });
  }
  assert.deepEqual(budget.snapshot(), { used: 0, remaining: 1, repositories: [] });
});
