import assert from 'node:assert/strict';
import test from 'node:test';

// Synthetic fixture only. The plan is sealed independently of the reports.
function sealInventory(ids, attempt, testedTree, runId) {
  if (typeof runId !== 'string' || !runId.trim()) throw new Error('invalid run ID');
  const shards = new Set(ids);
  if (!shards.size || shards.size !== ids.length) throw new Error('invalid shard inventory');
  return Object.freeze({ ids: Object.freeze([...shards].sort()), attempt, testedTree, runId });
}

function summarize(plan, reports) {
  const remaining = new Set(plan.ids);
  const coveredPaths = new Set();
  for (const report of reports) {
    if (report.runId !== plan.runId) throw new Error('wrong run ID');
    if (report.attempt !== plan.attempt) throw new Error('wrong attempt');
    if (report.actualTestedTree !== plan.testedTree) throw new Error('wrong tested tree');
    if (!remaining.delete(report.id)) throw new Error('unexpected or duplicate shard');
    for (const path of report.coveredPaths) coveredPaths.add(path);
  }
  if (remaining.size) throw new Error('missing shard');
  return { shardIds: plan.ids, coveredPaths: [...coveredPaths].sort() };
}

const tree = 'a'.repeat(40);
const plan = sealInventory(['unit', 'integration'], 2, tree, 'run-A');
const unit = { id: 'unit', runId: 'run-A', attempt: 2, actualTestedTree: tree, coveredPaths: ['unit.js', 'shared.js'] };
const integration = { ...unit, id: 'integration', coveredPaths: ['shared.js', 'integration.js'] };

function assertCompleteInEitherOrder() {
  const expected = {
    shardIds: ['integration', 'unit'],
    coveredPaths: ['integration.js', 'shared.js', 'unit.js'],
  };
  assert.deepEqual(summarize(plan, [unit, integration]), expected);
  assert.deepEqual(summarize(plan, [integration, unit]), expected);
}

test('complete shards yield the same exact coverage in either order', assertCompleteInEitherOrder);

test('same-tree shards from different runs cannot complete one plan', () => {
  const foreign = { ...integration, runId: 'run-B' };
  assert.throws(() => summarize(plan, [unit, foreign]), /wrong run ID/);
  assert.throws(() => summarize(plan, [foreign, unit]), /wrong run ID/);
  assert.throws(() => summarize(plan, [{ ...unit, runId: 'run-B' }, foreign]), /wrong run ID/);

  const missing = { ...integration };
  delete missing.runId;
  assert.throws(() => summarize(plan, [unit, missing]), /wrong run ID/);
  for (const invalid of [undefined, '', '   ', 42]) {
    assert.throws(() => sealInventory(plan.ids, 2, tree, invalid), /invalid run ID/);
    assert.throws(() => summarize(plan, [unit, { ...integration, runId: invalid }]), /wrong run ID/);
  }
  assertCompleteInEitherOrder();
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
  const sealed = sealInventory(ids, 2, tree, 'run-A');
  ids.pop();
  assert.throws(() => summarize(sealed, [unit]), /missing shard/);
  assert.throws(() => sealInventory(['unit', 'unit'], 2, tree, 'run-A'), /invalid shard inventory/);
});
