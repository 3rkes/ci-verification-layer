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

function record(runner, project, file, names, outcome) {
  const { CVL_ROOT: root, CVL_EVENTS_DIR: dir, CVL_REPO_ID: repo_id,
    CVL_HEAD_SHA: head_sha, CVL_RUN_ID: run_id, CVL_ATTEMPT_ID: attempt_id } = process.env
  if (!root || !dir || !repo_id || !run_id || !attempt_id ||
      !/^[a-f0-9]{40}$/.test(head_sha) || !outcome) return
  const relative = path.relative(root, file)
  if (!relative || relative.startsWith('..' + path.sep) || relative === '..' || path.isAbsolute(relative)) return
  const test_id = digest([runner, project, relative.split(path.sep).join('/'), names])
  const event = { version: 'test-events.v1', repo_id, head_sha, run_id, attempt_id, runner, test_id, outcome }
  const key = digest([repo_id, head_sha, run_id, attempt_id, runner, test_id])
  // A reader only consumes *.json. Concurrent deliveries publish whole records.
  fs.mkdirSync(dir, { recursive: true, mode: 0o700 })
  const temporary = path.join(dir, key + '.' + randomUUID() + '.tmp')
  try {
    fs.writeFileSync(temporary, JSON.stringify(event) + '\n', { mode: 0o600, flag: 'wx' })
    fs.renameSync(temporary, path.join(dir, key + '.json'))
  } finally {
    fs.rmSync(temporary, { force: true })
  }
}

module.exports = { exactName, record }
