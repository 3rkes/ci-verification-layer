import test from 'node:test'
import assert from 'node:assert/strict'
import { evaluateBudget } from './budget.mjs'

const complete = { reportComplete: true, finalization: 'success' }
function trace(duration) {
  // Concurrent rendering starts while the retried collection is still active.
  const start = 23_000
  return [
    ['invocation', start], ['collection-start', start + 100],
    ['backoff-start', start + 200], ['retry-start', start + 40_200],
    ['render-start', start + 640_000], ['collection-end', start + 810_000],
    ['render-end', start + 850_000], ['finalize-start', start + 850_100],
    ['output-finalized', start + duration]
  ]
}
const fast = [['invocation', 17], ['output-finalized', 117]]
for (const [name, markers, evidence, outcome, elapsedMs] of [
  ['14m59s including wait, retry, overlapping render and finalization passes', trace(899_000), complete, 'pass', 899_000],
  ['15m00s at output finalization fails', trace(900_000), complete, 'over budget', 900_000],
  ['15m00.001s at output finalization fails', trace(900_001), complete, 'over budget', 900_001],
  ['last millisecond under budget passes', trace(899_999), complete, 'pass', 899_999],
  ['repeated retries with equal ticks pass', [fast[0], ['retry-start', 17], ['retry-start', 17], ['output-finalized', 17]], complete, 'pass', 0],
  ['duplicate invocation fails', [fast[0], ...fast], complete, 'invalid timing', null],
  ['early completion before final completion fails', [...fast, fast[1]], complete, 'invalid timing', null],
  ['array-like marker fails', [fast[0], { 0: 'retry-start', 1: 18 }, fast[1]], complete, 'invalid timing', null],
  ['extra endpoint field fails', [[...fast[0], 'extra'], fast[1]], complete, 'invalid timing', null],
  ['blank event fails', [fast[0], ['   ', 18], fast[1]], complete, 'invalid timing', null],
  ['non-string event fails', [fast[0], [42, 18], fast[1]], complete, 'invalid timing', null],
  ['missing invocation fails', trace(899_000).slice(1), complete, 'invalid timing', null],
  ['missing final timestamp fails', [fast[0], ['output-finalized']], complete, 'invalid timing', null],
  ['missing final marker fails', trace(899_000).slice(0,-1), complete, 'invalid timing', null],
  ['missing intermediate timestamp fails', [fast[0], ['retry-start'], fast[1]], complete, 'invalid timing', null],
  ['backward intermediate timestamp fails', [fast[0], ['render-start', 16], fast[1]], complete, 'invalid timing', null],
  ['failed finalization fails', fast, { ...complete, finalization: 'failed' }, 'unconfirmed output', 100],
  ['fast incomplete report fails', fast, { ...complete, reportComplete: false }, 'unconfirmed output', 100],
  ['missing output receipt fails', fast, undefined, 'unconfirmed output', 100],
  ['missing finalization acknowledgement fails', fast, { reportComplete: true }, 'unconfirmed output', 100]
]) {
  test('simulated: ' + name, () => {
    assert.deepEqual(evaluateBudget(markers, evidence), { simulated: true, outcome, elapsedMs })
  })
}
