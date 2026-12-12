const { test } = require('node:test')
const assert = require('node:assert/strict')
const fs = require('node:fs')
const os = require('node:os')
const path = require('node:path')
const { spawnSync } = require('node:child_process')

const Ajv = require('ajv/dist/2020')
const formats = require('ajv-formats')
const { publish } = require('../events.cjs')
const validator = new Ajv()
formats(validator)
const validate = validator.compile(require(process.env.CVL_TEST_SCHEMA ||
  '../../../api/test-events.v1.schema.json'))

const component = path.resolve(__dirname, '..')
const root = path.join(component, 'fixtures')
const read = file => JSON.parse(fs.readFileSync(file, 'utf8'))

for (const runner of ['jest', 'vitest']) {
  test(runner + ' preserves native results and emits test-events.v1', t => {
    const tmp = fs.mkdtempSync(path.join(os.tmpdir(), 'cvl-'))
    t.after(() => fs.rmSync(tmp, { recursive: true, force: true }))
    const output = path.join(tmp, 'native.json')
    const sink = path.join(tmp, 'events')
    const blocked = path.join(tmp, 'regular-file')
    fs.writeFileSync(blocked, '')
    const isJest = runner === 'jest'
    const reporter = path.join(component, isJest ? 'jest.cjs' : 'vitest.mjs')
    function run(fail, attempt, destination, retry = false) {
      fs.rmSync(output, { force: true })
      const args = isJest
        ? [require.resolve('jest/bin/jest'), '--config', JSON.stringify({ rootDir: root }),
          '--runInBand', '--json', '--outputFile', output, '--reporters=default']
        : [path.join(component, 'node_modules/vitest/vitest.mjs'), 'run', '--root', root,
          '--globals', '--reporter=json', '--outputFile', output]
      if (retry && !isJest) args.push('--retry=1')
      if (destination) args.push((isJest ? '--reporters=' : '--reporter=') + reporter)
      const child = spawnSync(process.execPath, args, { cwd: root, timeout: 60000, env: {
        ...process.env, FIXTURE_RETRY: retry ? '1' : '0', FIXTURE_FAIL: String(fail), CVL_EVENTS_DIR: destination || '',
        CVL_ROOT: root, CVL_REPO_ID: 'r', CVL_RUN_ID: 'run', CVL_ATTEMPT_ID: attempt,
        CVL_HEAD_SHA: 'a'.repeat(40)
      } })
      assert.ifError(child.error)
      assert.equal(child.status, fail)
      return read(output).testResults.flatMap(suite => suite.assertionResults.map(item =>
        [path.basename(suite.name), item.fullName, item.status])).sort()
    }

    function events() {
      return fs.readdirSync(sink).sort().map(file => {
        const item = read(path.join(sink, file))
        assert.ok(validate(item), JSON.stringify(validate.errors))
        assert.equal(Object.hasOwn(item, 'coverage'), false)
        return item
      })
    }
    let initial
    for (const fail of [0, 1]) {
      const attempt = 'attempt-' + fail
      const baseline = run(fail, attempt)
      assert.equal(baseline.length, 5)
      assert.deepEqual(run(fail, attempt, sink), baseline)
      assert.deepEqual(run(fail, attempt, blocked), baseline)
      const current = events().filter(item => item.run_attempt_id === attempt)
      assert.equal(new Set(current.map(item => item.test_id)).size, 5)
      for (const item of current) {
        assert.deepEqual([item.repo, item.head_sha, item.run_id, item.runner, item.test_attempt],
          ['r', 'a'.repeat(40), 'run', runner, 1])
        assert.match(item.test_id, /^[a-f0-9]{64}$/)
      }
      assert.deepEqual(current.map(item => item.result).sort(),
        ['passed', 'passed', fail ? 'failed' : 'passed', 'skipped', 'skipped'].sort())
      if (!fail) {
        initial = events()
        for (const event of initial) publish(sink, event)
        assert.deepEqual(events(), initial)
        const conflictDir = path.join(tmp, 'conflict')
        const original = initial.find(event => event.result === 'passed')
        const conflicting = { ...original, result: 'failed' }
        publish(conflictDir, original)
        publish(conflictDir, conflicting)
        const copies = fs.readdirSync(conflictDir).map(file => read(path.join(conflictDir, file)))
        for (const event of copies) assert.ok(validate(event), JSON.stringify(validate.errors))
        assert.deepEqual(copies.map(event => event.result).sort(), ['failed', 'passed'])
        assert.ok(validate({ ...initial[0], coverage: [] }))
        assert.equal(validate({ ...initial[0], coverage: null }), false)
        assert.equal(validate({ ...initial[0], test_attempt: 0 }), false)
      } else {
        assert.equal(events().length, 10)
        assert.deepEqual(current.map(item => item.test_id).sort(), initial.map(item => item.test_id).sort())
      }
    }
    const retryBaseline = run(0, 'retry', undefined, true)
    assert.equal(retryBaseline.length, 6)
    assert.deepEqual(run(0, 'retry', sink, true), retryBaseline)
    assert.deepEqual(run(0, 'retry', blocked, true), retryBaseline)
    const retried = events().filter(item => item.run_attempt_id === 'retry' &&
      !initial.some(previous => previous.test_id === item.test_id))
    if (isJest) {
      assert.equal(new Set(retried.map(item => item.test_id)).size, 1)
      assert.deepEqual(retried.map(item => [item.test_attempt, item.result]).sort(),
        [[1, 'failed'], [2, 'passed']])
    } else {
      assert.deepEqual(retried, [])
    }
  })
}
