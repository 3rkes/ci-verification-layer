'use strict'
const { test } = require('node:test')
const assert = require('node:assert/strict')
const fs = require('node:fs')
const os = require('node:os')
const path = require('node:path')
const { spawnSync } = require('node:child_process')
const { randomUUID } = require('node:crypto')

const cli = path.join(__dirname, 'cli.cjs')
const fixture = path.join(__dirname, 'fixture.json')
const expected = '{"status":"partial","observedWasteMinutes":7,"totalWasteMinutes":null}\n'

function fresh(t) {
  const dir = fs.mkdtempSync(path.join(os.tmpdir(), 'offline-'))
  t.after(() => fs.rmSync(dir, { recursive: true, force: true }))
  return dir
}

// Exercise the README's redirect, including truncation before a failed rerun.
function run(cwd, input, env = {}) {
  const result = spawnSync('/bin/sh', ['-c', 'exec "$1" "$2" "$3" > report.json',
    'quickstart', process.execPath, cli, input], { cwd, env, encoding: 'utf8', timeout: 5000 })
  assert.ifError(result.error)
  return { status: result.status, stderr: result.stderr,
    report: fs.readFileSync(path.join(cwd, 'report.json'), 'utf8') }
}

test('Integration cold quickstart discovers a partial report with unknown total', t => {
  const dir = fresh(t)
  assert.deepEqual(fs.readdirSync(dir), [])
  assert.deepEqual(run(dir, fixture), { status: 0, stderr: '', report: expected })
  assert.deepEqual(fs.readdirSync(dir), ['report.json'])
})

test('Integration synthetic credential tripwire stays unread with poison tokens', t => {
  const home = fresh(t)
  const config = path.join(home, '.config', 'gh')
  fs.mkdirSync(config, { recursive: true })
  const trap = path.join(config, 'hosts.yml')
  const poison = 'synthetic-' + randomUUID()
  fs.writeFileSync(trap, 'github.com:\n  oauth_token: ' + poison + '\n')
  const epoch = new Date(1000)
  fs.utimesSync(trap, epoch, new Date())
  const baseline = fs.statSync(trap).atimeMs
  const clean = run(fresh(t), fixture)
  assert.deepEqual(clean, { status: 0, stderr: '', report: expected })
  assert.deepEqual(run(fresh(t), fixture, { HOME: home, GH_TOKEN: poison, GITHUB_TOKEN: poison }), clean)
  assert.equal(fs.statSync(trap).atimeMs, baseline)
  fs.readFileSync(trap)
  assert.ok(fs.statSync(trap).atimeMs > baseline, 'positive control must detect a synthetic file read')
})

test('Integration missing local input exits one and clears stale report', t => {
  const dir = fresh(t)
  assert.equal(run(dir, fixture).report, expected)
  assert.deepEqual(run(dir, 'synthetic-private-' + randomUUID()), {
    status: 1, stderr: 'Local input is missing or unreadable.\n', report: ''
  })
})
