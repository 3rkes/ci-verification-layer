import test from 'node:test'
import assert from 'node:assert/strict'
import { isDeepStrictEqual } from 'node:util'

// Each entry lists the expected page keys for one attempt, starting at attempt 1.
const expected = [['start', 'next'], ['start']]

function reconcile(run, manifest, deliveries) {
  let complete = Boolean(run && manifest.length)
  const measured = { jobs: 0, seconds: 0, retrySeconds: 0 }

  for (const [index, keys] of manifest.entries()) {
    const attempt = index + 1
    const seen = new Map()
    if (!keys.length || new Set(keys).size !== keys.length) complete = false
    for (const key of keys) {
      const matches = deliveries.filter(p =>
        p.run === run && p.attempt === attempt && p.key === key)
      if (!key || !matches.length || !matches.every(p => isDeepStrictEqual(p, matches[0]))) {
        complete = false
        break
      }

      for (const job of matches[0].jobs) {
        if (seen.has(job.id)) {
          if (!isDeepStrictEqual(seen.get(job.id), job)) complete = false
          continue
        }
        if (!job.id || job.status !== 'completed' ||
            !Number.isSafeInteger(job.seconds) || job.seconds < 0) {
          complete = false
          continue
        }
        seen.set(job.id, job)
        measured.jobs++
        measured.seconds += job.seconds
        if (attempt > 1) measured.retrySeconds += job.seconds
      }
    }
  }

  return {
    measured,
    fullSeconds: complete ? measured.seconds : null,
    verifiedRetrySeconds: complete ? measured.retrySeconds : null
  }
}

const first = { run: 'run-A', attempt: 1, key: 'start', jobs: [
  { id: 'A-11', name: 'build', status: 'completed', seconds: 12 }
] }
const last = { run: 'run-A', attempt: 1, key: 'next', jobs: [
  { id: 'A-12', name: 'build', status: 'completed', seconds: 8 }
] }
const retry = { run: 'run-A', attempt: 2, key: 'start', jobs: [
  { id: 'A-21', name: 'build', status: 'completed', seconds: 5 }
] }
const siblingFirst = { run: 'run-B', attempt: 1, key: 'start', jobs: [
  { id: 'B-11', name: 'build', status: 'completed', seconds: 12 }
] }
const siblingLast = { run: 'run-B', attempt: 1, key: 'next', jobs: [
  { id: 'B-12', name: 'build', status: 'completed', seconds: 8 }
] }
const siblingRetry = { run: 'run-B', attempt: 2, key: 'start', jobs: [
  { id: 'B-21', name: 'build', status: 'completed', seconds: 5 }
] }

function check(result, jobs, seconds, retrySeconds, complete) {
  assert.deepEqual(result, {
    measured: { jobs, seconds, retrySeconds },
    fullSeconds: complete ? seconds : null,
    verifiedRetrySeconds: complete ? retrySeconds : null
  })
}

test('both clean runs complete with their own pages', () => {
  const deliveries = [first, last, retry, siblingFirst, siblingLast, siblingRetry]
  for (const run of ['run-A', 'run-B']) {
    check(reconcile(run, expected, deliveries), 3, 25, 5, true)
  }
})

test('same-subtotal borrowed page preserves prefix and measured retry', () => {
  check(reconcile('run-A', expected, [first, siblingLast, retry]), 2, 17, 5, false)
})

test('borrowed retry leaves verified retry zero unknown', () => {
  check(reconcile('run-A', expected, [first, last, siblingRetry]), 2, 20, 0, false)
})

test('out-of-order pages and identical redelivery reconcile once', () => {
  check(reconcile('run-A', expected, [retry, last, structuredClone(last), first]), 3, 25, 5, true)
})

test('overlapping page rows reconcile by execution ID despite shared names', () => {
  const overlap = { ...last, jobs: [...first.jobs, ...last.jobs] }
  check(reconcile('run-A', expected, [overlap, retry, first]), 3, 25, 5, true)
})

test('wrong attempt cannot supply the expected next page', () => {
  check(reconcile('run-A', expected, [first, { ...last, attempt: 2 }, retry]), 2, 17, 5, false)
})

test('unexpected page key cannot supply the expected next page', () => {
  check(reconcile('run-A', expected, [first, { ...last, key: 'other' }, retry]), 2, 17, 5, false)
})

test('missing first page blocks later rows of that attempt', () => {
  check(reconcile('run-A', expected, [last, retry]), 1, 5, 5, false)
})

test('conflicting redelivery preserves only the verified prefix of the attempt', () => {
  const conflict = { ...last, jobs: [{ ...last.jobs[0], id: 'A-other' }] }
  check(reconcile('run-A', expected, [first, last, conflict, retry]), 2, 17, 5, false)
})

test('complete first attempt verifies zero retry seconds', () => {
  check(reconcile('run-A', [['start', 'next']], [last, first]), 2, 20, 0, true)
})
