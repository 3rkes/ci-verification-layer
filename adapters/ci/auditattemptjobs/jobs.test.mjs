import assert from 'node:assert/strict'
import { readFileSync } from 'node:fs'
import test from 'node:test'
import { ReadJobs } from './jobs.mjs'

const fixture = () => JSON.parse(readFileSync(new URL('./synthetic.json', import.meta.url)))
const scope = [1, 2].map(run_attempt => ({ repository_id: 11, run_id: 22, run_attempt }))
const expected = {
  ...scope[0], id: 31,
  created_at: '2001-01-01T01:00:00.000Z',
  started_at: '2001-01-01T01:01:00.000Z',
  completed_at: '2001-01-01T01:02:00.000Z',
}

test('TestAttemptJobIdentity', () => {
  const [first, second] = fixture()
  first.page_count = 2
  const repeat = { ...first, page: 2, jobs: [expected, { ...expected, id: 33 }] }
  assert.deepEqual(ReadJobs(scope, [repeat, second, first]), [
    { ...scope[0], complete: true, jobs: [expected, { ...expected, id: 33 }] },
    { ...scope[1], complete: true, jobs: [{ ...expected, ...scope[1], id: 32 }] },
  ])
  for (const field of ['repository_id', 'run_id', 'run_attempt', 'id']) {
    const pages = fixture()
    pages[0].jobs[0][field] = field === 'id' ? 0 : 99
    assert.deepEqual(ReadJobs(scope, pages)[0], { ...scope[0], complete: false, jobs: [] })
  }
  assert.throws(() => ReadJobs([scope[0], scope[0]], []), /Duplicate/)
  assert.throws(() => ReadJobs([{ ...scope[0], run_id: 0 }], []), /Invalid/)
})

test('TestMissingPageKeepsSibling', () => {
  const [first, second] = fixture()
  first.page_count = 3
  const last = { ...first, page: 3, jobs: [{ ...expected, id: 33 }] }
  const sibling = { ...scope[1], complete: true, jobs: [{ ...expected, ...scope[1], id: 32 }] }
  assert.deepEqual(ReadJobs(scope, [first, last, second]), [
    { ...scope[0], complete: false, jobs: [expected, { ...expected, id: 33 }] }, sibling,
  ])
  assert.deepEqual(ReadJobs(scope, [{ ...first, repository_id: 12 }, second]), [
    { ...scope[0], complete: false, jobs: [] }, sibling,
  ])
})

test('TestConflictCannotReappear', () => {
  const [first, second] = fixture()
  first.jobs.push({ ...expected, completed_at: '2001-01-01T01:03:00Z' },
    expected, { ...expected, id: 33 })
  const [partial, sibling] = ReadJobs(scope, [first, second])
  assert.deepEqual(partial, { ...scope[0], complete: false, jobs: [{ ...expected, id: 33 }] })
  assert.equal(sibling.complete, true)
})

test('TestTimestampProjection', () => {
  const [first] = fixture()
  for (const started_at of [undefined, null, '2001-02-30T01:01:00Z',
    '2001-01-01T01:01:00.0001Z', '2001-01-01T00:00:00Z', '2001-01-01T02:00:00Z']) {
    first.jobs = [{ ...expected, started_at }]
    assert.deepEqual(ReadJobs(scope, [first])[0], { ...scope[0], complete: false, jobs: [] })
  }
  const waiting = { ...expected, started_at: null, completed_at: null }
  first.jobs = [waiting]
  assert.deepEqual(ReadJobs(scope, [first])[0], { ...scope[0], complete: true, jobs: [waiting] })
})
