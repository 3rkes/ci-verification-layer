import assert from 'node:assert/strict'
import test from 'node:test'

// Synthetic job attempts only. UTC epoch seconds, [00:00Z, next 00:00Z).
const from = Date.UTC(2026, 0, 1) / 1000
const until = Date.UTC(2026, 0, 2) / 1000
const at = seconds => from + seconds
const job = (start, end) => [at(start), at(end)]
const valid = value => Number.isSafeInteger(value) && Math.abs(value) <= 8.64e12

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

  const known = { unionSeconds: 0, runnerSeconds: 0 }
  let coveredUntil = from
  for (const [start, end] of intervals.sort(([a], [b]) => a - b)) {
    known.runnerSeconds += end - start
    known.unionSeconds += Math.max(0, end - Math.max(start, coveredUntil))
    coveredUntil = Math.max(coveredUntil, end)
  }
  return { known, total: complete ? known : null, queueWaitSeconds: null, billing: null, developerWaitSeconds: null }
}

function check(jobs, union, runner, complete = true) {
  const known = { unionSeconds: union, runnerSeconds: runner }
  assert.deepEqual(observe(jobs), {
    known, total: complete ? known : null, queueWaitSeconds: null, billing: null, developerWaitSeconds: null,
  })
}

test('TestObservedIntervalUnion', () => {
  // Offsets in seconds from midnight. PR B overlaps both attempts of PR A.
  const prA = job(-10, 20)
  const prB = job(10, 40)
  const prARetry = job(20, 47)
  const afterGap = job(86_390, 86_405)
  check([prA, prB], 40, 50)
  check([prA, prB, prARetry], 47, 77)
  check([afterGap, prA, prB, prARetry], 57, 87)
})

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
  check([job(-5, 0), job(86_400, 86_405)], 0, 0)
  check([job(-5, 5), job(86_395, 86_405)], 10, 10)
  check([job(0, 86_400), job(30, 30)], 86_400, 86_400)
})

test('missing end preserves known time and leaves totals unknown', () => {
  check([job(0, 5), [at(3)]], 5, 5, false)
  check([[undefined, at(5)]], 0, 0, false)
  check([[at(3), null]], 0, 0, false)
})

test('invalid endpoints cannot contribute or certify totals', () => {
  for (const invalid of [[null, at(5)], [String(from), at(5)], [NaN, at(5)],
    [from, Infinity], [from, 9e15], [from + 0.5, at(5)], job(5, 2)]) {
    check([job(10, 15), invalid], 5, 5, false)
  }
})
