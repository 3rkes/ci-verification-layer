const { test } = require('node:test');
const assert = require('node:assert/strict');
const { serializePartial } = require('./wire.cjs');

const id = { decision: 'fixture-d', head: 'a'.repeat(40), run: 'fixture-r', attempt: 2 };
const proof = { ...id, terminal: true };
const snapshot = { ...id, misses: [{ raw: 'PRIVATE-A' }, { log: 'PRIVATE-B' }], actor: 'PRIVATE-C' };
function expectWire(input, evidence, lowerBound, terminal) {
  assert.deepEqual(JSON.parse(serializePartial(input, evidence)), {
    comparisonComplete: false, observedMissesLowerBound: lowerBound, totalMisses: null, terminal
  });
}

test('partial wire emits only allowlisted aggregates even with matching terminal proof', () => {
  expectWire(snapshot, proof, 2, 'confirmed');
});
test('stale, absent or malformed proof leaves terminal unknown and retains observed misses', () => {
  for (const evidence of [null, {}, { ...proof, terminal: 'true' },
    ...Object.keys(id).map(key => ({ ...proof, [key]: key === 'attempt' ? 1 : 'stale' }))]) {
    expectWire(snapshot, evidence, 2, 'unknown');
  }
  expectWire({ misses: [] }, { terminal: true }, 0, 'unknown');
});
test('empty observations give a zero lower bound while absent observations stay unknown', () => {
  expectWire({ ...id, misses: [] }, null, 0, 'unknown');
  expectWire(id, null, null, 'unknown');
  assert.throws(() => serializePartial({ ...id, misses: 'PRIVATE' }, proof), TypeError);
});
