import { createHash } from 'node:crypto';
import assert from 'node:assert/strict';
import test from 'node:test';

// Independent synthetic journal. The window is [10,20) in event ticks.
// The receipt also bounds the arrival sequence visible to that benchmark.
const journal = [
  { arrival: 1, tick: 10, id: 'a', seconds: 0 },
  { arrival: 2, tick: 19, id: 'b', seconds: null },
  { arrival: 3, tick: 20, id: 'c', seconds: 9 },
  { arrival: 4, tick: 19, id: 'b', seconds: 4 },
];

function receipt(rows, through) {
  const latest = new Map();
  for (const row of rows) {
    if (row.arrival <= through && row.tick >= 10 && row.tick < 20) {
      latest.set(row.id, row.seconds);
    }
  }
  const transcript = JSON.stringify([...latest]);
  const bytes = JSON.stringify(['journal-v1', 10, 20, through, transcript]);
  return { transcript, id: createHash('sha256').update(bytes).digest('hex') };
}

test('delayed arrival preserves the original bounded transcript and receipt', () => {
  const original = receipt(journal.slice(0, 3), 3);
  assert.equal(original.transcript, '[["a",0],["b",null]]');
  assert.equal(original.id, '94a79fe7826fa3c1a06e30d79ab780299d08f27d00adcd2657b98c22f8fb615d');
  assert.deepEqual(receipt(journal, 3), original);
});

test('normalized correction requires a distinct receipt and rejects the old ID', () => {
  const corrected = receipt(journal, 4);
  assert.equal(corrected.transcript, '[["a",0],["b",4]]');
  assert.equal(corrected.id, '54d76ed50ce44c52fd163c557614f46f84a18efd7829bb5c6140326dd76ae4d2');
  assert.notEqual(corrected.id, receipt(journal, 3).id);
  // Even reusing the old cutoff cannot bind changed content to the old ID.
  const edited = journal.map(row => row.arrival === 2 ? { ...row, seconds: 4 } : row);
  assert.notEqual(receipt(edited, 3).id, receipt(journal, 3).id);
});
