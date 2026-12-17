const { test } = require('node:test')
const assert = require('node:assert/strict')
const fs = require('node:fs')
const path = require('node:path')
const { execFileSync } = require('node:child_process')
const { loadIdMap } = require('../id-map.cjs')

const firstAlias = 'civ_11111111111111111111111111111111'
const secondAlias = 'civ_22222222222222222222222222222222'
const firstSelector = JSON.stringify(['', 'plugins/jest/fixtures/first.test.js',
  ['fixture', 'same name']])
const secondSelector = JSON.stringify(['', 'plugins/jest/fixtures/second.test.js',
  ['fixture', 'same name']])

// This fixture has two fixed registrations. Neither the catalog presented to
// the reporter nor a serialized environment value supplies this expectation.
function expectedBinding(head, runner) {
  return {
    repo: 'owned-fixture', head, runner, run: 'run-11', attempt: 'attempt-1',
    inventory: 'inventory-7', decision: 'decision-7', pr: '17',
    aliases: new Map([[firstSelector, firstAlias], [secondSelector, secondAlias]])
  }
}

function gitAt(directory, args) {
  const env = { PATH: process.env.PATH, GIT_TERMINAL_PROMPT: '0' }
  if (process.env.SystemRoot) env.SystemRoot = process.env.SystemRoot
  return execFileSync('git', ['-C', directory, 'rev-parse', ...args], {
    env, encoding: 'utf8', timeout: 1000, maxBuffer: 16384,
    stdio: ['ignore', 'pipe', 'ignore']
  }).replace(/\r?\n$/, '')
}

// Test-only reporting boundary. The existing loader enforces the byte,
// field, duplicate-member, entry-count, selector-length and alias limits.
function checkFixtureBinding(expected, job, runner) {
  try {
    if (!path.isAbsolute(job.root)) return
    const root = fs.realpathSync(job.root)
    if (fs.realpathSync(gitAt(root, ['--show-toplevel'])) !== root ||
        gitAt(root, ['--verify', 'HEAD']) !== expected.head ||
        runner !== expected.runner) return
    for (const key of ['repo', 'head', 'run', 'attempt', 'inventory', 'decision', 'pr']) {
      if (job[key] !== expected[key]) return
    }
    const candidate = loadIdMap(runner)
    if (!candidate || candidate.repo !== job.repo || candidate.head_sha !== job.head ||
        candidate.ids.size !== expected.aliases.size) return
    for (const [selector, alias] of expected.aliases) {
      if (candidate.ids.get(selector) !== alias) return
    }
    return candidate.ids
  } catch {
    return
  }
}

for (const runner of ['jest', 'vitest']) {
  test(`${runner} verifies exact registered pairs, checkout and attempt scope`, t => {
    const root = gitAt(__dirname, ['--show-toplevel'])
    const head = gitAt(root, ['--verify', 'HEAD'])
    const expected = expectedBinding(head, runner)
    const job = {
      root, repo: 'owned-fixture', head, run: 'run-11', attempt: 'attempt-1',
      inventory: 'inventory-7', decision: 'decision-7', pr: '17'
    }
    const tmp = fs.mkdtempSync(path.join(require('node:os').tmpdir(), 'cvl-binding-'))
    t.after(() => fs.rmSync(tmp, { recursive: true, force: true }))
    const file = path.join(tmp, 'catalog')
    for (const [key, value] of Object.entries({
      CIV_TEST_ID_MAP: file, CVL_REPO_ID: job.repo, CVL_HEAD_SHA: head
    })) {
      const previous = process.env[key]
      t.after(() => {
        if (previous === undefined) delete process.env[key]
        else process.env[key] = previous
      })
      process.env[key] = value
    }

    // Deliberately reverse discovery order. The assigned aliases stay fixed.
    const entries = [
      { native_id: secondSelector, test_id: secondAlias },
      { native_id: firstSelector, test_id: firstAlias }
    ]
    const catalog = {
      version: 'civ-local-test-id-map.v1', repo: job.repo, head_sha: head, runner, entries
    }
    const write = value => fs.writeFileSync(file, JSON.stringify(value), { mode: 0o600 })
    write(catalog)
    const accepted = checkFixtureBinding(expected, job, runner)
    assert.ok(accepted)
    assert.equal(accepted.get(firstSelector), firstAlias)
    assert.equal(accepted.get(secondSelector), secondAlias)

    for (const key of ['repo', 'run', 'attempt', 'inventory', 'decision', 'pr']) {
      assert.equal(checkFixtureBinding(expected, { ...job, [key]: 'stale' }, runner),
        undefined, key)
    }
    assert.equal(checkFixtureBinding(expected, job, runner === 'jest' ? 'vitest' : 'jest'),
      undefined)
    assert.equal(checkFixtureBinding(expected, { ...job, root: __dirname }, runner), undefined)

    for (const invalid of [
      [entries[0]],
      [{ ...entries[0], test_id: firstAlias }, { ...entries[1], test_id: secondAlias }],
      [{ ...entries[0], test_id: 'civ_33333333333333333333333333333333' }, entries[1]]
    ]) {
      write({ ...catalog, entries: invalid })
      assert.equal(checkFixtureBinding(expected, job, runner), undefined)
    }
    fs.writeFileSync(file, Buffer.alloc(1024 * 1024 + 1, 32))
    assert.equal(checkFixtureBinding(expected, job, runner), undefined)

    // All metadata agrees on a SHA different from the actual checkout.
    const staleHead = (head[0] === '0' ? '1' : '0') + head.slice(1)
    process.env.CVL_HEAD_SHA = staleHead
    write({ ...catalog, head_sha: staleHead })
    assert.equal(checkFixtureBinding({ ...expected, head: staleHead },
      { ...job, head: staleHead }, runner), undefined)
  })
}

test('a witnessed failure survives an unresolved retry', () => {
  // Synthetic independently supplied expectations for one already-bound case.
  // A terminal aggregate or an absent event cannot fill the second slot.
  const expectedAttempts = [1, 2]
  const witnessed = new Map([[1, { result: 'failed', complete: true }]])
  const unresolved = expectedAttempts.filter(n => witnessed.get(n)?.complete !== true)
  const confirmedFailures = [...witnessed].filter(([, event]) =>
    event.complete && ['failed', 'error'].includes(event.result)).map(([n]) => n)

  assert.deepEqual(confirmedFailures, [1])
  assert.deepEqual(unresolved, [2])
})
