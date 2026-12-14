import assert from 'node:assert/strict';
import test from 'node:test';
import { auditCoverage } from './audit.js';

const day = 86_400_000;
const start = Date.UTC(2026, 3, 1);
const end = Date.UTC(2026, 4, 1);
const request = { repositoryId: 40501, workflows: ['build', 'lint'], start, end };
const days = Array.from({ length: 30 }, (_, i) => start + i * day);
const roster = days.flatMap(date => [
  { workflow: 'build', date, units: 2 },
  { workflow: 'lint', date, units: 1 },
]);
// Independent synthetic retention inventory, scoped to immutable repository ID.
const proof = {
  repositoryId: 40501, workflows: ['lint', 'build'],
  start: Date.UTC(2026, 3, 1), end: Date.UTC(2026, 4, 1),
  partitions: ['lint', 'build'].flatMap(workflow =>
    days.map(date => ({ workflow, start: date, end: date + day, expectedRows: 1 }))),
};

test('30-day roster remains partial with one uncovered retention day', () => {
  assert.equal(new Set(roster.map(row => row.date)).size, 30);
  const partitions = proof.partitions.filter(p => p.start !== days[12]);
  assert.deepEqual(auditCoverage(request, roster, { ...proof, partitions }),
    { status: 'partial', reason: 'uncovered workflow day', subtotal: 90 });
});

test('disjoint workflow substitution preserves subtotal but leaves coverage partial', () => {
  const substitute = workflow => workflow === 'lint' ? 'docs' : workflow;
  const swapped = roster.map(row => ({ ...row, workflow: substitute(row.workflow) }));
  const partitions = proof.partitions.map(p => ({ ...p, workflow: substitute(p.workflow) }));
  assert.deepEqual(auditCoverage(request, swapped, {
    ...proof, workflows: ['build', 'docs'], partitions,
  }), { status: 'partial', reason: 'workflow scope lacks matching proof', subtotal: 90 });
  // Even a matching header cannot cover an omitted workflow.
  assert.equal(auditCoverage(request, swapped, { ...proof,
    partitions: partitions.filter(p => p.workflow === 'build'),
  }).status, 'partial');
});

test('matching independent proof covers every selected workflow over the exact window', () => {
  assert.deepEqual(auditCoverage(request, roster, proof), { status: 'complete', subtotal: 90 });
});

test('receipt alone, another immutable repo, or either shifted endpoint remains partial', () => {
  for (const other of [null, { receipt: 'synthetic' }, { ...proof, repositoryId: 40502 },
    { ...proof, start: start - 1 }, { ...proof, end: end + 1 }]) {
    assert.equal(auditCoverage(request, roster, other).status, 'partial');
  }
});

test('unchanged full proof rejects disjoint roster workflow at equal subtotal', () => {
  const swapped = roster.map(row => row.workflow === 'lint' ? { ...row, workflow: 'docs' } : row);
  assert.deepEqual(auditCoverage(request, swapped, proof),
    { status: 'partial', reason: 'roster differs from certified workflow-day counts', subtotal: 90 });
});

test('unchanged proof rejects a roster row moved between covered days', () => {
  const shifted = roster.map(row => row.workflow === 'lint' && row.date === start
    ? { ...row, date: start + day } : row);
  assert.equal(auditCoverage(request, shifted, proof).status, 'partial');
});

test('absent row requires a certified zero count for that workflow-day', () => {
  const absent = roster.filter(row => row.workflow !== 'lint' || row.date !== start);
  assert.equal(auditCoverage(request, absent, proof).status, 'partial');
  const partitions = proof.partitions.map(p => p.workflow === 'lint' && p.start === start
    ? { ...p, expectedRows: 0 } : p);
  assert.deepEqual(auditCoverage(request, absent, { ...proof, partitions }),
    { status: 'complete', subtotal: 89 });
});

test('matching header without partitions remains partial', () => {
  const { partitions, ...header } = proof;
  assert.deepEqual(auditCoverage(request, roster, header),
    { status: 'partial', reason: 'missing coverage partitions', subtotal: 90 });
});
