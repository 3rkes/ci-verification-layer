import assert from 'node:assert/strict'
import test from 'node:test'

// Synthetic job attempts only. UTC epoch milliseconds, [00:00, 01:00).
const from = Date.UTC(2026, 0, 1)
const minute = 60_000
const until = from + 60 * minute
const at = minutes => from + minutes * minute
const job = (start, end) => [at(start), at(end)]
const valid = value => Number.isSafeInteger(value) && Math.abs(value) <= 8.64e15

// Runner time is raw execution, without billing rules or queue time.
function observe(jobs) {
  const intervals = []
  let complete = true
  for (const [start, end] of jobs) {
    if (!valid(start) || !valid(end) || end < start) {
      complete = false
      continue
    }
    const left = Math.max(start, from)
    const right = Math.min(end, until)
    if (left < right) intervals.push([left, right])
  }

  const known = { unionMs: 0, runnerMs: 0 }
  let coveredUntil = from
  for (const [start, end] of intervals.sort(([a], [b]) => a - b)) {
    known.runnerMs += end - start
    known.unionMs += Math.max(0, end - Math.max(start, coveredUntil))
    coveredUntil = Math.max(coveredUntil, end)
  }
  return { known, total: complete ? known : null, queueWaitMs: null, developerWaitMs: null }
}

function check(jobs, union, runner, complete = true) {
  const known = { unionMs: union * minute, runnerMs: runner * minute }
  assert.deepEqual(observe(jobs), {
    known, total: complete ? known : null, queueWaitMs: null, developerWaitMs: null,
  })
}

test('overlap counts nested and parallel execution once in the union', () => {
  check([job(8, 15), job(0, 10), job(1, 3)], 15, 19)
})

test('disjoint jobs exclude the idle gap', () => {
  check([job(0, 5), job(20, 30)], 15, 15)
})

test('retry adds only its uncovered tail while another job runs', () => {
  check([job(0, 5), job(0, 10), job(5, 12)], 12, 22)
})

test('exact boundaries exclude outside contacts and clip crossing jobs', () => {
  check([job(-5, 0), job(60, 65)], 0, 0)
  check([job(-5, 5), job(55, 65)], 10, 10)
  check([job(0, 60), job(30, 30)], 60, 60)
})

test('missing end preserves known time and leaves totals unknown', () => {
  check([job(0, 5), [at(3)]], 5, 5, false)
  check([[at(3), null]], 0, 0, false)
})

test('invalid endpoints cannot contribute or certify totals', () => {
  for (const invalid of [[null, at(5)], [String(from), at(5)], [NaN, at(5)],
    [from, Infinity], [from, 9e15], [from + 0.5, at(5)], job(5, 2)]) {
    check([job(10, 15), invalid], 5, 5, false)
  }
})
