const test = require('node:test')
const assert = require('node:assert/strict')
const { execFileSync } = require('node:child_process')
const { FixtureStore } = require('./fixture')

test('printed report retains generation one through the interrupted write and advances to three', () => {
  const output = execFileSync(process.execPath, [require.resolve('./fixture')], { encoding: 'utf8' })
  const firstPair = { generation: 1, summary: 'summary-1', detail: 'detail-1' }
  assert.deepEqual(output.trimEnd().split('\n').map(line => JSON.parse(line)), [
    { latestAttempt: { generation: 1, status: 'complete' }, latestComplete: firstPair },
    { latestAttempt: { generation: 2, status: 'incomplete' }, latestComplete: firstPair },
    { latestAttempt: { generation: 3, status: 'complete' },
      latestComplete: { generation: 3, summary: 'summary-3', detail: 'detail-3' } }
  ])
})

test('a lone summary with no earlier complete generation leaves the report unavailable', () => {
  const store = new FixtureStore()
  store.append('orphan summary', 'unwritten detail', { interruptAfterSummary: true })
  assert.deepEqual(store.read(), {
    latestAttempt: { generation: 1, status: 'incomplete' }, latestComplete: null
  })
})
