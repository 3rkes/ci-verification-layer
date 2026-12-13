const { test } = require('node:test')
const assert = require('node:assert/strict')
const fs = require('node:fs')
const os = require('node:os')
const path = require('node:path')
const { execFileSync } = require('node:child_process')
const { withBinding } = require('../binding.cjs')
const JestReporter = require('../jest.cjs')

test('bound native observations isolate observer errors and reject stale inputs', async t => {
  const tmp = fs.realpathSync(fs.mkdtempSync(path.join(os.tmpdir(), 'cvl-owned-')))
  t.after(() => fs.rmSync(tmp, { recursive: true, force: true }))
  const root = path.join(tmp, 'checkout')
  fs.mkdirSync(root)
  const env = {
    PATH: process.env.PATH, HOME: tmp, GIT_CONFIG_NOSYSTEM: '1',
    GIT_AUTHOR_NAME: 'Fixture', GIT_AUTHOR_EMAIL: 'fixture@example.invalid',
    GIT_COMMITTER_NAME: 'Fixture', GIT_COMMITTER_EMAIL: 'fixture@example.invalid'
  }
  if (process.env.SystemRoot) env.SystemRoot = process.env.SystemRoot
  const git = (args, input) => execFileSync('git', args, {
    cwd: root, env, input, encoding: 'utf8', timeout: 3000
  }).trimEnd()
  git(['init', '--quiet', '--template='])
  const file = path.join(root, 'owned.test.js')
  fs.writeFileSync(file, '// owned fixture\n')
  git(['add', '--', 'owned.test.js'])
  const tree = git(['write-tree'])
  const expectedHead = git(['commit-tree', tree, '-m', 'registered fixture'])
  git(['update-ref', 'HEAD', expectedHead])

  const native = JSON.stringify(['', 'owned.test.js', ['private fixture']])
  const alias = 'civ_' + '1'.repeat(32)
  const catalog = path.join(tmp, 'catalog')
  const sink = path.join(tmp, 'ordinary-events')
  function writeCatalog(token) {
    fs.writeFileSync(catalog, JSON.stringify({
      version: 'civ-local-test-id-map.v1', repo: 'fixture', runner: 'jest',
      head_sha: expectedHead, entries: [{ native_id: native, test_id: token }]
    }), { mode: 0o600 })
  }
  writeCatalog(alias)
  for (const [key, value] of Object.entries({
    CVL_ROOT: root, CVL_HEAD_SHA: expectedHead, CVL_REPO_ID: 'fixture',
    CVL_RUN_ID: 'run-11', CVL_ATTEMPT_ID: 'attempt-1',
    CIV_TEST_ID_MAP: catalog, CVL_EVENTS_DIR: sink
  })) {
    const original = process.env[key]
    t.after(() => {
      if (original === undefined) delete process.env[key]
      else process.env[key] = original
    })
    process.env[key] = value
  }
  const decisions = new Map([['run-11/attempt-1', {
    repo: 'fixture', head_sha: expectedHead, runner: 'jest', inventory_id: 'inventory-7',
    decision_id: 'decision-7', pr: '17', run_id: 'run-11', run_attempt_id: 'attempt-1'
  }]])
  const inventories = new Map([['inventory-7', {
    repo: 'fixture', head_sha: expectedHead, runner: 'jest', inventory_id: 'inventory-7',
    aliases: new Map([[native, alias]])
  }]])
  const deliveries = []
  const sources = {
    checkout: () => ({
      repo: 'fixture', root: git(['rev-parse', '--show-toplevel']),
      head_sha: git(['rev-parse', '--verify', 'HEAD'])
    }),
    lookupAttempt: (run, attempt) => decisions.get(run + '/' + attempt),
    lookupInventory: id => inventories.get(id),
    observe: (event, scope) => deliveries.push({ event, scope })
  }
  function deliver(reporter) {
    reporter.onTestResult({ path: file, context: { config: { id: 'fixture' } } }, {
      testFilePath: file, testResults: [{
        title: 'private fixture', ancestorTitles: [], status: 'failed', invocations: 1, duration: 3
      }]
    })
  }
  const Bound = withBinding(JestReporter, sources)
  deliver(new Bound())
  assert.equal(deliveries.length, 1)
  assert.equal(deliveries[0].event.result, 'failed')
  assert.equal(deliveries[0].event.test_id, alias)
  assert.equal(deliveries[0].scope.decision_id, 'decision-7')
  assert.equal(Object.hasOwn(deliveries[0].event, 'coverage'), false)
  assert.equal(JSON.stringify(deliveries).includes('private fixture'), false)

  let calls = 0
  const throwing = withBinding(JestReporter, { ...sources, observe() {
    calls++
    throw Error('owned observer failure')
  } })
  deliver(new throwing())
  const rejecting = withBinding(JestReporter, { ...sources, observe() {
    calls++
    return { then(_resolve, reject) { reject(Error('owned async failure')) } }
  } })
  deliver(new rejecting())
  // Let thenable assimilation and the unhandled-rejection checkpoint finish.
  await new Promise(resolve => setImmediate(resolve))
  assert.equal(calls, 2)
  assert.equal(fs.existsSync(sink), false)

  for (const name of ['checkout', 'lookupAttempt', 'lookupInventory']) {
    let invoked = 0
    const AsyncLookup = withBinding(JestReporter, {
      ...sources,
      [name]() {
        invoked++
        return Promise.reject(Error('owned lookup failure'))
      }
    })
    const instance = new AsyncLookup()
    assert.equal(invoked, 1, name)
    assert.equal(instance.mapping, undefined, name)
    deliver(instance)
  }
  // In strict mode any unhandled lookup rejection fails this process.
  await new Promise(resolve => setImmediate(resolve))
  assert.equal(deliveries.length, 1)
  assert.equal(fs.existsSync(sink), false)

  writeCatalog('civ_' + '2'.repeat(32))
  deliver(new Bound())
  writeCatalog(alias)
  process.env.CVL_ATTEMPT_ID = 'attempt-2'
  deliver(new Bound())
  process.env.CVL_ATTEMPT_ID = 'attempt-1'
  const differentHead = git(['commit-tree', tree, '-p', expectedHead, '-m', 'different checkout'])
  git(['update-ref', 'HEAD', differentHead, expectedHead])
  deliver(new Bound())
  assert.equal(deliveries.length, 1)
  assert.equal(fs.existsSync(sink), false)
})
