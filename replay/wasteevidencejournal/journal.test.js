import assert from 'node:assert/strict';
import test from 'node:test';

// Fixed fictional capture, including a measured zero and an unknown.
const journal = {
  capture: 'c-9d7', invocation: 'i-261', period: ['2031-04-01', '2031-05-01'],
  openedMs: 12000, sealedMs: 18500,
  receipts: { 'r-48a': 9, 'r-d62': 3, 'r-725': 0, 'r-b19': null },
};

// Handwritten independently of the journal. Artifact order has no meaning.
const report = {
  capture: 'c-9d7', invocation: 'i-261', period: ['2031-04-01', '2031-05-01'],
  durationMs: 6500, knownMinutes: 12,
  artifacts: [['r-b19', null], ['r-725', 0], ['r-48a', 9], ['r-d62', 3]],
};

function matches(record, candidate) {
  const minutes = Object.values(record.receipts);
  const receipts = new Map(candidate.artifacts);
  return record.capture === candidate.capture &&
    record.invocation === candidate.invocation &&
    candidate.period.length === 2 &&
    candidate.period.every((date, index) => date === record.period[index]) &&
    candidate.durationMs === record.sealedMs - record.openedMs &&
    candidate.knownMinutes === minutes.reduce((sum, value) => sum + (value ?? 0), 0) &&
    receipts.size === candidate.artifacts.length &&
    receipts.size === minutes.length &&
    Object.entries(record.receipts).every(([id, value]) => receipts.get(id) === value);
}

test('fictional capture matches report identity and receipts', () => {
  assert.equal(matches(journal, report), true);
});

for (const [name, change] of [
  ['different capture with equal duration and subtotal', r => { r.capture = 'c-37b'; }],
  ['another invocation of the same capture', r => { r.invocation = 'i-512'; }],
  ['shifted period of equal length', r => { r.period = ['2031-04-02', '2031-05-02']; }],
  ['substituted receipt with equal minutes', r => { r.artifacts[2][0] = 'r-222'; }],
  ['duplicate receipt', r => { r.artifacts[0] = r.artifacts[1]; }],
  ['swapped minutes preserving subtotal', r => { r.artifacts[2][1] = 3; r.artifacts[3][1] = 9; }],
  ['measured zero exchanged with unknown', r => { r.artifacts[0][1] = 0; r.artifacts[1][1] = null; }],
  ['incorrect elapsed duration', r => { r.durationMs = 6501; }],
  ['incorrect known subtotal', r => { r.knownMinutes = 13; }],
]) {
  test('journal rejects ' + name, () => {
    const candidate = structuredClone(report);
    change(candidate);
    assert.equal(matches(journal, candidate), false);
  });
}
