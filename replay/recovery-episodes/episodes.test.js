import assert from 'node:assert/strict'
import test from 'node:test'
import { recoveryEpisodes } from './episodes.js'

const scope = { revision: 'r1', lane: 'unit', runner: 'linux', matrix: 'node22' }
function event(eventId, kind, completedAt, changes = {}) {
  return { eventId, kind, completedAt, pr: 'A', ...scope, ...changes }
}
const history = [
  event('a', 'failure', 10), event('b', 'failure', 14),
  event('c', 'recovery', 25), event('d', 'recovery', 29),
  event('e', 'failure', 35)
]
const resolved = {
  ...scope, firstFailureAt: 10, status: 'resolved', recoveredAt: 25,
  durationSeconds: 15, lowerBoundSeconds: null
}
const censored = {
  ...scope, firstFailureAt: 35, status: 'right-censored', recoveredAt: null,
  durationSeconds: null, lowerBoundSeconds: 15
}
const expected = { A: [resolved, censored] }

test('10 and 14 to 25 resolve once, 29 is idle, 35 stays open through 50', () => {
  assert.deepEqual(recoveryEpisodes(history, 50), expected)
})

test('shuffled redeliveries preserve both episodes and leave input untouched', () => {
  const input = Object.freeze([4, 2, 1, 3, 0, 2, 4, 0].map(i => Object.freeze({ ...history[i] })))
  assert.deepEqual(recoveryEpisodes(input, 50), expected)
})

test('matching recovery at inclusive cutoff 50 closes the second episode', () => {
  assert.deepEqual(recoveryEpisodes([...history, event('f', 'recovery', 50)], 50),
    { A: [resolved, { ...resolved, firstFailureAt: 35, recoveredAt: 50 }] })
})

for (const [name, changes] of Object.entries({
  'after cutoff': { completedAt: 51 },
  'same second': { completedAt: 35 },
  'earlier recovery': { completedAt: 34 },
  'missing completion': { completedAt: undefined },
  'null completion': { completedAt: null },
  skip: { kind: 'skip' },
  cancellation: { kind: 'cancelled' },
  'unverified success': { kind: 'success' },
  ...Object.fromEntries(['pr', ...Object.keys(scope)].map(k => ['different ' + k, { [k]: 'other' }])),
  ...Object.fromEntries(['eventId', 'pr', ...Object.keys(scope)].map(k => ['missing ' + k, { [k]: undefined }]))
})) {
  test(name + ' leaves first failure and bounded incomplete evidence intact', () => {
    assert.deepEqual(recoveryEpisodes([...history, event('f', 'recovery', 40, changes)], 50), expected)
  })
}

test('success or recovery alone and undated failure produce no measurement', () => {
  assert.deepEqual(recoveryEpisodes([
    event('a', 'success', 10), event('b', 'recovery', 12), event('c', 'failure', null)
  ], 50), {})
})

test('independent PRs and simultaneous lanes remain separate', () => {
  assert.deepEqual(recoveryEpisodes([
    ...history, event('g', 'failure', 35, { pr: 'B' }),
    event('h', 'failure', 35, { lane: 'integration' }),
    event('i', 'recovery', 45, { pr: 'B' })
  ], 50), {
    A: [resolved, censored, { ...censored, lane: 'integration' }],
    B: [{ ...resolved, firstFailureAt: 35, recoveredAt: 45, durationSeconds: 10 }]
  })
})

test('failure at cutoff has zero lower bound and unknown duration', () => {
  assert.deepEqual(recoveryEpisodes([history[4]], 35), { A: [{ ...censored, lowerBoundSeconds: 0 }] })
  assert.throws(() => recoveryEpisodes(history, null), RangeError)
})
