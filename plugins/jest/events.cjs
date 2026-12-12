const { createHash, randomUUID } = require('node:crypto')
const fs = require('node:fs')
const path = require('node:path')

const digest = parts => createHash('sha256').update(JSON.stringify(parts)).digest('hex')

// Count identically named cases in the runner's module result order.
function exactName(names, occurrences) {
  const key = JSON.stringify(names)
  const ordinal = occurrences.get(key) || 0
  occurrences.set(key, ordinal + 1)
  return [names, ordinal]
}

function safeId(value) {
  return typeof value === 'string' && value.trim().length > 0 &&
    Array.from(value).length <= 1024 && !/[\x00-\x1f\x7f]/u.test(value)
}

function record(runner, project, file, names, result, test_attempt, duration, observed_at) {
  const { CVL_ROOT: root, CVL_EVENTS_DIR: dir, CVL_REPO_ID: repo,
    CVL_HEAD_SHA: head_sha, CVL_RUN_ID: run_id, CVL_ATTEMPT_ID: run_attempt_id } = process.env
  if (!root || !dir || ![repo, run_id, run_attempt_id].every(safeId) ||
      !/^(?:[0-9a-f]{40}|[0-9a-f]{64})$/.test(head_sha) || !result ||
      !Number.isSafeInteger(test_attempt) || test_attempt < 1 ||
      !Number.isFinite(duration) || duration < 0) return
  const relative = path.relative(root, file)
  if (!relative || relative.startsWith('..' + path.sep) || relative === '..' || path.isAbsolute(relative)) return
  const test_id = digest([runner, project, relative.split(path.sep).join('/'), names])
  publish(dir, { version: 'test-events.v1', repo, head_sha, runner, run_id, run_attempt_id,
    test_id, test_attempt, result, observed_at, duration_ms: Math.round(duration) })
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

module.exports = { exactName, record, publish }
