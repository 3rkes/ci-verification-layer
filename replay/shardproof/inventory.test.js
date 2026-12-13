import assert from 'node:assert/strict';
import test from 'node:test';

// Synthetic fixture only. The plan is sealed independently of the reports.
function sealInventory(ids, attempt, testedTree) {
  const shards = new Set(ids);
  if (!shards.size || shards.size !== ids.length) throw new Error('invalid shard inventory');
  return Object.freeze({ ids: Object.freeze([...shards].sort()), attempt, testedTree });
}

function summarize(plan, reports) {
  const remaining = new Set(plan.ids);
  const coveredPaths = new Set();
  for (const report of reports) {
    if (report.attempt !== plan.attempt) throw new Error('wrong attempt');
    if (report.actualTestedTree !== plan.testedTree) throw new Error('wrong tested tree');
    if (!remaining.delete(report.id)) throw new Error('unexpected or duplicate shard');
    for (const path of report.coveredPaths) coveredPaths.add(path);
  }
  if (remaining.size) throw new Error('missing shard');
  return { shardIds: plan.ids, coveredPaths: [...coveredPaths].sort() };
}

const tree = 'a'.repeat(40);
const plan = sealInventory(['unit', 'integration'], 2, tree);
const unit = { id: 'unit', attempt: 2, actualTestedTree: tree, coveredPaths: ['unit.js', 'shared.js'] };
const integration = { ...unit, id: 'integration', coveredPaths: ['shared.js', 'integration.js'] };

test('complete shards yield the same exact coverage in either order', () => {
  const expected = {
    shardIds: ['integration', 'unit'],
    coveredPaths: ['integration.js', 'shared.js', 'unit.js'],
  };
  assert.deepEqual(summarize(plan, [unit, integration]), expected);
  assert.deepEqual(summarize(plan, [integration, unit]), expected);
});

test('missing shard leaves the sealed plan incomplete', () => {
  assert.throws(() => summarize(plan, [unit]), /missing shard/);
});

test('a duplicate report rejects completion even when all IDs are present', () => {
  assert.throws(() => summarize(plan, [integration, unit, unit]), /duplicate shard/);
});

test('an unexpected shard cannot stand in for a planned shard', () => {
  assert.throws(() => summarize(plan, [unit, { ...integration, id: 'extra' }]), /unexpected/);
});

test('wrong run attempt rejects completion', () => {
  assert.throws(() => summarize(plan, [unit, { ...integration, attempt: 1 }]), /wrong attempt/);
});

test('wrong actual tested tree rejects completion', () => {
  assert.throws(() => summarize(plan, [unit, { ...integration, actualTestedTree: 'b'.repeat(40) }]),
    /wrong tested tree/);
});

test('sealing takes an independent snapshot and rejects duplicate planned IDs', () => {
  const ids = ['unit', 'integration'];
  const sealed = sealInventory(ids, 2, tree);
  ids.pop();
  assert.throws(() => summarize(sealed, [unit]), /missing shard/);
  assert.throws(() => sealInventory(['unit', 'unit'], 2, tree), /invalid shard inventory/);
});
