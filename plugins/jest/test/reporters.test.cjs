const { test } = require('node:test')
const assert = require('node:assert/strict')
const fs = require('node:fs')
const os = require('node:os')
const path = require('node:path')
const { spawnSync } = require('node:child_process')

const component = path.resolve(__dirname, '..')
const root = path.join(component, 'fixtures')
const read = file => JSON.parse(fs.readFileSync(file, 'utf8'))

for (const runner of ['jest', 'vitest']) {
  test(runner + ' preserves native results and emits the provisional contract', t => {
    const tmp = fs.mkdtempSync(path.join(os.tmpdir(), 'cvl-'))
    t.after(() => fs.rmSync(tmp, { recursive: true, force: true }))
    const output = path.join(tmp, 'native.json')
    const sink = path.join(tmp, 'events')
    const blocked = path.join(tmp, 'regular-file')
    fs.writeFileSync(blocked, '')
    const isJest = runner === 'jest'
    const reporter = path.join(component, isJest ? 'jest.cjs' : 'vitest.mjs')
    function run(fail, attempt, destination) {
      fs.rmSync(output, { force: true })
      const args = isJest
        ? [require.resolve('jest/bin/jest'), '--config', JSON.stringify({ rootDir: root }),
          '--runInBand', '--json', '--outputFile', output, '--reporters=default']
        : [path.join(component, 'node_modules/vitest/vitest.mjs'), 'run', '--root', root,
          '--globals', '--reporter=json', '--outputFile', output]
      if (destination) args.push((isJest ? '--reporters=' : '--reporter=') + reporter)
      const child = spawnSync(process.execPath, args, { cwd: root, timeout: 60000, env: {
        ...process.env, FIXTURE_FAIL: String(fail), CVL_EVENTS_DIR: destination || '',
        CVL_ROOT: root, CVL_REPO_ID: 'r', CVL_RUN_ID: 'run', CVL_ATTEMPT_ID: attempt,
        CVL_HEAD_SHA: 'a'.repeat(40)
      } })
      assert.ifError(child.error)
      assert.equal(child.status, fail)
      return read(output).testResults.flatMap(suite => suite.assertionResults.map(item =>
        [path.basename(suite.name), item.fullName, item.status])).sort()
    }

    const events = () => fs.readdirSync(sink).sort().map(file => read(path.join(sink, file)))
    let initial
    for (const fail of [0, 1]) {
      const attempt = 'attempt-' + fail
      const baseline = run(fail, attempt)
      assert.equal(baseline.length, 5)
      assert.deepEqual(run(fail, attempt, sink), baseline)
      assert.deepEqual(run(fail, attempt, blocked), baseline)
      const current = events().filter(item => item.attempt_id === attempt)
      assert.equal(new Set(current.map(item => item.test_id)).size, 5)
      for (const item of current) {
        assert.deepEqual(Object.keys(item).sort(), [
          'version', 'repo_id', 'head_sha', 'run_id', 'attempt_id', 'runner', 'test_id', 'outcome'
        ].sort())
        assert.deepEqual([item.version, item.repo_id, item.head_sha, item.run_id, item.runner],
          ['test-events.v1', 'r', 'a'.repeat(40), 'run', runner])
        assert.match(item.test_id, /^[a-f0-9]{64}$/)
      }
      assert.deepEqual(current.map(item => item.outcome).sort(),
        ['passed', 'passed', fail ? 'failed' : 'passed', 'skipped', 'todo'].sort())
      if (!fail) {
        initial = events()
        assert.deepEqual(run(fail, attempt, sink), baseline)
        assert.deepEqual(events(), initial)
      } else {
        assert.equal(events().length, 10)
        assert.deepEqual(current.map(item => item.test_id).sort(), initial.map(item => item.test_id).sort())
      }
    }
  })
}
