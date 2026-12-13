const { createHash, randomUUID } = require('node:crypto')
const fs = require('node:fs')
const path = require('node:path')
const { bindingFor } = require('./binding.cjs')

const digest = parts => createHash('sha256').update(JSON.stringify(parts)).digest('hex')

function safeId(value) {
  return typeof value === 'string' && value.trim().length > 0 &&
    Array.from(value).length <= 1024 && !/[\x00-\x1f\x7f]/u.test(value)
}

function record(mapping, runner, project, file, names, result, test_attempt, duration, observed_at) {
  const { CVL_ROOT: root, CVL_EVENTS_DIR: dir, CVL_REPO_ID: repo,
    CVL_HEAD_SHA: head_sha, CVL_RUN_ID: run_id, CVL_ATTEMPT_ID: run_attempt_id } = process.env
  const binding = bindingFor(mapping)
  if (!mapping || mapping.repo !== repo || mapping.head_sha !== head_sha || !root ||
      (!binding && !dir) || ![repo, run_id, run_attempt_id].every(safeId) ||
      !/^(?:[0-9a-f]{40}|[0-9a-f]{64})(?![\s\S])/.test(head_sha) || !result ||
      !Number.isSafeInteger(test_attempt) || test_attempt < 1 ||
      !Number.isFinite(duration) || duration < 0) return
  if (binding && (runner !== binding.scope.runner || run_id !== binding.scope.run_id ||
      run_attempt_id !== binding.scope.run_attempt_id || root !== binding.root ||
      !path.isAbsolute(file) || fs.realpathSync(file) !== file)) return
  const relative = path.relative(root, file)
  if (!relative || relative.startsWith('..' + path.sep) || relative === '..' || path.isAbsolute(relative)) return
  const native = JSON.stringify([project, relative.split(path.sep).join('/'), names])
  const test_id = mapping.ids.get(native)
  if (!test_id) return
  const event = { version: 'test-events.v1', repo, head_sha, runner, run_id, run_attempt_id,
    test_id, test_attempt, result, observed_at, duration_ms: Math.round(duration) }
  if (binding) {
    try {
      Promise.resolve(binding.observe(event, binding.scope)).catch(() => {})
    } catch { /* A synchronous observer failure also leaves delivery unresolved. */ }
    return
  }
  publish(dir, event)
}

function publish(dir, event) {
  // Identical payloads share one file. Conflicting observations remain available
  // for the consumer to detect under the schema's seven-field identity.
  const key = digest(event)
  fs.mkdirSync(dir, { recursive: true, mode: 0o700 })
  const temporary = path.join(dir, key + '.' + randomUUID() + '.tmp')
  try {
    fs.writeFileSync(temporary, JSON.stringify(event) + '\n', { mode: 0o600, flag: 'wx' })
    fs.renameSync(temporary, path.join(dir, key + '.json'))
  } finally {
    fs.rmSync(temporary, { force: true })
  }
}

module.exports = { record, publish }
