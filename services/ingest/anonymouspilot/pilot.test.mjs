import test from 'node:test'
import assert from 'node:assert/strict'
import { readFileSync } from 'node:fs'
import { createLedger } from './pilot.mjs'

const fixture = path => JSON.parse(readFileSync(
  new URL('../../../adapters/ci/' + path, import.meta.url), 'utf8'))
const pages = fixture('auditattemptjobs/synthetic.json')
const canaries = fixture('auditprojection/testdata/response.json')
const quota = (limit = 10, remaining = limit) => ({ limit, remaining })
const plan = {
  enabled: true, teamOnlyVerified: true, coverageReviewed: true,
  sharedAccounting: true, repository: 11, windows: 3,
  limits: { repository: quota(), team: quota(), origin: quota() },
  scope: pages.map(({ repository_id, run_id, run_attempt }) =>
    ({ repository_id, run_id, run_attempt, older: true }))
}
const ok = (kind, page = { page: 1, page_count: 1 }) =>
  ({ kind, page, status: 'ok', truncated: false })
const script = [ok('runs'), ok('pulls'), { ...ok('older', { page: 1, page_count: 1, parents: plan.scope }), parentsAvailable: true },
  ...pages.map(page => ok('jobs', page))]
const run = (changes = {}, events = script) => createLedger()({ ...plan, ...changes }, events)
const stopped = (reason, attempts) => ({ reason, attempts, complete: false, jobs: [] })

test('default off, explicit prerequisites, one repository and at most three windows', () => {
  assert.deepEqual(createLedger()(), stopped('blocked', 0))
  for (const key of ['enabled', 'teamOnlyVerified', 'coverageReviewed', 'sharedAccounting'])
    for (const value of [false, undefined, 'yes'])
      assert.deepEqual(run({ [key]: value }), stopped('blocked', 0))
  for (const windows of [0, 4, 1.5, undefined])
    assert.deepEqual(run({ windows }), stopped('blocked', 0))
  assert.deepEqual(run({ repository: 12 }), stopped('scope', 0))
})

test('one shared slot blocks expansion after success or failure', () => {
  for (const events of [script, [{ status: 'denied' }]]) {
    const simulate = createLedger()
    const first = simulate(plan, events)
    assert.deepEqual(simulate({ ...plan, repository: 12 }, script),
      stopped('review-required', first.attempts))
  }
})

test('each shared limit binds independently, including existing spend and rounded reserve', () => {
  for (const key of Object.keys(plan.limits)) {
    const withQuota = value => run({ limits: { ...plan.limits, [key]: value } })
    for (const value of [undefined, quota(10, 11), quota(10, -1), quota(10, 2.5), {}])
      assert.deepEqual(withQuota(value), stopped('unknown-budget', 0))
    assert.deepEqual(withQuota(quota(11, 3)), stopped('reserve', 0))
    assert.deepEqual(withQuota(quota(11, 7)), stopped('reserve', 4))
    assert.deepEqual(withQuota(quota(11, 8)), { attempts: 5, complete: true, jobs: [] })
  }
})

test('all attempted reads charged through first failure with fixed errors', () => {
  for (const status of ['denied', 'throttled', 'unknown-budget', 'timeout', canaries.raw_response]) {
    for (const index of script.keys()) {
      const events = script.with(index, { status, ...canaries })
      const reason = ['denied', 'throttled', 'unknown-budget'].includes(status) ? status : 'failed'
      assert.deepEqual(run({}, events), stopped(reason, index + 1))
    }
  }
})

test('older controls, contiguous pagination and both attempts required', () => {
  assert.deepEqual(run({}, script.with(2, ok('older'))), stopped('older-parent', 3))
  assert.deepEqual(run({}, script.slice(0, -1)), stopped('pagination', 4))
  assert.deepEqual(run({}, script.with(4, script[3])), stopped('scope', 5))
  for (const index of script.keys()) {
    const event = script[index]
    assert.deepEqual(run({}, script.with(index, { ...event, truncated: true })),
      stopped('pagination', index + 1))
    const missing = { ...event, page: { ...event.page, page_count: 2 } }
    assert.equal(run({}, script.with(index, missing)).reason, 'pagination')
  }
  const two = [1, 2].map(page => ok('runs', { page, page_count: 2 }))
  assert.deepEqual(run({}, [...two, ...script.slice(1)]), { attempts: 6, complete: true, jobs: [] })
})

test('job starts in fixed half-open UTC interval, even under an earlier parent', () => {
  const events = structuredClone(script)
  const job = events[3].page.jobs[0]
  Object.assign(job, canaries.run, { id: 31, run_attempt: 1, branch: 'BRANCH_CANARY',
    completed_at: '2026-12-18T16:56:00Z' })
  for (const [time, included] of [
    ['2026-11-18T16:54:59.999Z', false], ['2026-11-18T16:55:00.000Z', true],
    ['2026-12-18T16:54:59.999Z', true], ['2026-12-18T16:55:00.000Z', false]
  ]) {
    job.started_at = time
    const safe = { repository_id: 11, run_id: 22, run_attempt: 1, id: 31, created_at: '2001-01-01T01:00:00.000Z',
      started_at: time, completed_at: '2026-12-18T16:56:00.000Z' }
    assert.deepEqual(run({}, events), { attempts: 5, complete: true, jobs: included ? [safe] : [] })
  }
  job.started_at = canaries.raw_response
  assert.deepEqual(run({}, events), stopped('incomplete', 5))
  assert.deepEqual(run({ scope: [canaries.run] }), stopped('scope', 0))
  assert.deepEqual(run({ scope: [...plan.scope, plan.scope[0]] }), stopped('invalid-fixture', 0))
})

test('updated shared use can only reduce remaining attempts', () => {
  const limits = { ...plan.limits, origin: quota(10, 3) }
  const events = script.with(0, { ...script[0], limits })
  assert.deepEqual(run({}, events.with(1, { ...script[1], limits: plan.limits })),
    stopped('reserve', 2))
  assert.deepEqual(run({}, script.with(4, { ...script[4], limits: {} })),
    stopped('unknown-budget', 5))
})

test('unmatched older rerun cannot pass on availability flag alone', () => {
  const events = structuredClone(script)
  events[2].page.parents.pop()
  assert.deepEqual(run({}, events), stopped('older-parent', 3))
})
