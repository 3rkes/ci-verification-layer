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
    const mapPath = path.join(tmp, 'private-map')
    const canary = 'synthetic-private-canary'
    const cases = [
      ['first', ['fixture', 'same name']], ['second', ['fixture', 'same name']],
      ['first', ['conditional ' + canary]], ['first', ['skipped']], ['first', ['unfinished']],
      ['first', ['retry once']], ['first', ['ambiguous']], ['second', ['unknown inventory case']]
    ]
    const entries = cases.map(([file, names], index) => ({
      native_id: JSON.stringify(['', file + '.test.js', names]),
      test_id: 'civ_' + String(index + 1).padStart(32, '0')
    }))
    const mapping = { version: 'civ-local-test-id-map.v1', repo: 'r', head_sha: 'a'.repeat(40), runner, entries }
    fs.writeFileSync(mapPath, JSON.stringify(mapping))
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
        ...process.env, CIV_TEST_ID_MAP: mapPath, FIXTURE_RETRY: retry ? '1' : '0', FIXTURE_FAIL: String(fail), CVL_EVENTS_DIR: destination || '',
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
        assert.match(file, /^[0-9a-f]{64}\.json$/)
        assert.ok(!fs.readFileSync(path.join(sink, file), 'utf8').includes(canary))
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
      assert.equal(baseline.length, 8)
      assert.deepEqual(run(fail, attempt, sink), baseline)
      assert.deepEqual(run(fail, attempt, blocked), baseline)
      const current = events().filter(item => item.run_attempt_id === attempt)
      assert.equal(new Set(current.map(item => item.test_id)).size, 5)
      assert.deepEqual(current.map(item => item.test_id).sort(), entries.slice(0, 5).map(entry => entry.test_id))
      assert.equal(current.find(item => item.test_id === entries[2].test_id).result, fail ? 'failed' : 'passed')
      for (const item of current) {
        assert.deepEqual([item.repo, item.head_sha, item.run_id, item.runner, item.test_attempt],
          ['r', 'a'.repeat(40), 'run', runner, 1])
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
    assert.equal(retryBaseline.length, 9)
    assert.deepEqual(run(0, 'retry', sink, true), retryBaseline)
    assert.deepEqual(run(0, 'retry', blocked, true), retryBaseline)
    const retried = events().filter(item => item.run_attempt_id === 'retry' &&
      !initial.some(previous => previous.test_id === item.test_id))
    if (isJest) {
      assert.deepEqual([...new Set(retried.map(item => item.test_id))], [entries[5].test_id])
      assert.deepEqual(retried.map(item => [item.test_attempt, item.result]).sort(),
        [[1, 'failed'], [2, 'passed']])
    } else {
      assert.deepEqual(retried, [])
    }

    const invalidSink = path.join(tmp, 'invalid-events')
    const failedBaseline = run(1, 'invalid')
    for (const invalid of [
      JSON.stringify(mapping).replace('"repo":', '"repo":"other","repo":'),
      JSON.stringify(mapping).replace('"test_id":', '"test_id":"ignored","test_\\u0069d":'),
      { ...mapping, entries: [{ ...entries[0], test_id: entries[0].test_id + '\n' }] },
      undefined, '{', ' '.repeat(1024 * 1024 + 1),
      { ...mapping, repo: 'other' }, { ...mapping, head_sha: 'b'.repeat(40) },
      { ...mapping, runner: isJest ? 'vitest' : 'jest' }, { ...mapping, version: 'unknown' },
      { ...mapping, entries: [...entries, { ...entries[0], test_id: 'civ_' + 'f'.repeat(32) }] },
      { ...mapping, entries: [...entries, { ...entries[0], native_id: 'different' }] },
      { ...mapping, entries: [{ ...entries[0], test_id: canary }] }
    ]) {
      fs.rmSync(mapPath, { force: true })
      if (invalid !== undefined) fs.writeFileSync(mapPath,
        typeof invalid === 'string' ? invalid : JSON.stringify(invalid))
      assert.deepEqual(run(1, 'invalid', invalidSink), failedBaseline)
      assert.equal(fs.existsSync(invalidSink), false)
    }
  })
}
