const test = require('node:test')
const assert = require('node:assert/strict')

// Synthetic controls only. Each delivery claims a full inventory of starts.
// jobId is independently supplied and stable within one run across attempts.
function reconcile(runId, lastAttempt, deliveries) {
  const attempts = Array.from({ length: lastAttempt }, () => [])
  const owners = new Map()
  let complete = true
  for (const delivery of deliveries) {
    if (delivery.runId !== runId) continue
    const { attempt, starts } = delivery
    attempts[attempt - 1].push(starts)
    for (const { id, jobId, seconds } of starts) {
      const evidence = JSON.stringify([attempt, jobId, seconds])
      if (owners.has(id) && owners.get(id) !== evidence) {
        owners.set(id, null)
        complete = false
      } else {
        owners.set(id, evidence)
      }
    }
  }

  const seen = new Set()
  const repeated = []
  for (const snapshots of attempts) {
    if (!snapshots.length) {
      complete = false
      continue
    }
    // Keep only executions present and consistent in every redelivery.
    const inventories = snapshots.map(rows => new Map(rows.map(row => [row.id, row])))
    const agreed = [...inventories[0].values()].filter(row =>
      owners.get(row.id) && inventories.every(index => index.has(row.id)))
    if (inventories.some(index => index.size !== agreed.length)) complete = false
    for (const row of agreed) {
      if (seen.has(row.jobId)) repeated.push(row)
    }
    for (const row of agreed) seen.add(row.jobId)
  }
  return {
    repeatedIds: repeated.map(row => row.id).sort(),
    repeatedSeconds: complete ? repeated.reduce((sum, row) => sum + row.seconds, 0) : null
  }
}

const start = (id, jobId, seconds) => ({ id, jobId, seconds, name: 'test' })
const inventory = (attempt, ...starts) => ({ runId: 'r', attempt, starts })
const first = inventory(1, start('a1', 'a', 10), start('b1', 'b', 20))
const retry = start('a2', 'a', 7)
const second = inventory(2, retry, start('c2', 'c', 20))

test('redelivery and reordered starts count each execution once', () => {
  assert.deepEqual(reconcile('r', 2, [second, first, first, inventory(2, ...second.starts.toReversed(), retry)]),
    { repeatedIds: ['a2'], repeatedSeconds: 7 })
})

test('partial rerun excludes a later first start despite identical name and duration', () => {
  assert.deepEqual(reconcile('r', 2, [first, second]), { repeatedIds: ['a2'], repeatedSeconds: 7 })
})

test('a request with a confirmed empty inventory has zero repeats', () => {
  assert.deepEqual(reconcile('r', 2, [first, inventory(2)]), { repeatedIds: [], repeatedSeconds: 0 })
})

test('a request without inventory leaves the total unknown', () => {
  assert.deepEqual(reconcile('r', 2, [first]), { repeatedIds: [], repeatedSeconds: null })
})

test('a missing middle attempt preserves a verified repeat across the gap', () => {
  assert.deepEqual(reconcile('r', 3, [first, inventory(3, start('b3', 'b', 5))]),
    { repeatedIds: ['b3'], repeatedSeconds: null })
})

test('conflicting inventories preserve only agreed repeats', () => {
  const disputed = inventory(2, retry, start('b2', 'b', 11))
  assert.deepEqual(reconcile('r', 2, [first, disputed, second]),
    { repeatedIds: ['a2'], repeatedSeconds: null })
})

test('conflicting execution identity invalidates that match in either order', () => {
  const changed = inventory(2, start('a2', 'b', 7), second.starts[1])
  for (const pair of [[second, changed], [changed, second]]) {
    assert.deepEqual(reconcile('r', 2, [first, ...pair]), { repeatedIds: [], repeatedSeconds: null })
  }
})

test('another run and same-attempt starts cannot establish a prior execution', () => {
  const other = { ...first, runId: 'other' }
  assert.deepEqual(reconcile('r', 2, [other, inventory(1), inventory(2, retry, start('x', 'a', 7))]),
    { repeatedIds: [], repeatedSeconds: 0 })
})

test('later first starts qualify only when executed again on a subsequent attempt', () => {
  const third = inventory(3, start('c3', 'c', 4), start('a3', 'a', 9))
  assert.deepEqual(reconcile('r', 3, [third, first, second]),
    { repeatedIds: ['a2', 'a3', 'c3'], repeatedSeconds: 20 })
})

test('TestVerifiedRepeatedExecutions', () => {
  const requested = [first]
  assert.deepEqual(reconcile('r', 2, requested),
    { repeatedIds: [], repeatedSeconds: null }, 'request alone supplies no execution')

  const partial = [first, second, second]
  assert.deepEqual(reconcile('r', 2, partial),
    { repeatedIds: ['a2'], repeatedSeconds: 7 }, 'only a2 repeats, c2 first starts and b never reruns')

  const reused = inventory(2, start('a1', 'a', 10))
  assert.deepEqual(reconcile('r', 2, [first, reused]),
    { repeatedIds: [], repeatedSeconds: null }, 'reused execution ID cannot prove a distinct start')

  const third = inventory(3, start('a3', 'a', 9), start('c3', 'c', 4))
  const observed = [...partial, third]
  assert.deepEqual(reconcile('r', 3, observed),
    { repeatedIds: ['a2', 'a3', 'c3'], repeatedSeconds: 20 }, 'each distinct later match counts once')
  assert.deepEqual(reconcile('r', 4, observed),
    { repeatedIds: ['a2', 'a3', 'c3'], repeatedSeconds: null }, 'missing inventory preserves verified repeats')
})
