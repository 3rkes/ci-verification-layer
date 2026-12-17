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

for (const key of ['decision', 'head', 'run']) {
  test('matching blank ' + key + ' leaves terminal unknown', () => {
    for (const blank of [' ', '\t', ' \t ']) {
      const input = { ...snapshot, [key]: blank };
      const evidence = { ...proof, [key]: blank };
      expectWire(input, evidence, 2, 'unknown');
      expectWire({ ...input, misses: [] }, evidence, 0, 'unknown');
      expectWire({ ...id, [key]: blank }, evidence, null, 'unknown');
    }
  });

  test('nonblank ' + key + ' must match exactly including padding', () => {
    const padded = ' ' + id[key] + '\t';
    const input = { ...snapshot, [key]: padded };
    const evidence = { ...proof, [key]: padded };
    expectWire(input, evidence, 2, 'confirmed');
    expectWire(input, proof, 2, 'unknown');
    expectWire(snapshot, evidence, 2, 'unknown');
  });
}

const [first, last] = snapshot.misses;
for (const [kind, misses] of [
  ['leading hole', [, first, last]],
  ['middle hole', [first, , last]],
  ['trailing hole', [first, last, ,]],
  ['null row', [first, null, last]],
  ['undefined row', [first, undefined, last]]
]) {
  test('partial wire rejects ' + kind + ' without exposing evidence', () => {
    assert.throws(() => serializePartial({ ...snapshot, misses }, proof), {
      name: 'TypeError', message: 'Invalid miss collection'
    });
  });
}
