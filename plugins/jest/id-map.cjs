const fs = require('node:fs')

const maxBytes = 1024 * 1024
const hasFields = (value, fields) => value && typeof value === 'object' &&
  Object.keys(value).length === fields.length && fields.every(field => Object.hasOwn(value, field))

function loadIdMap(runner) {
  let fd
  try {
    fd = fs.openSync(process.env.CIV_TEST_ID_MAP, fs.constants.O_RDONLY | fs.constants.O_NONBLOCK)
    const stat = fs.fstatSync(fd)
    if (!stat.isFile() || stat.size > maxBytes || !stat.size) return
    const buffer = Buffer.alloc(stat.size + 1)
    let length = 0
    while (length < buffer.length) {
      const count = fs.readSync(fd, buffer, length, buffer.length - length)
      if (!count) break
      length += count
    }
    if (length !== stat.size) return
    const data = JSON.parse(new TextDecoder('utf-8', { fatal: true }).decode(buffer.subarray(0, length)))
    if (!hasFields(data, ['version', 'repo', 'head_sha', 'runner', 'entries']) ||
        data.version !== 'civ-local-test-id-map.v1' || data.runner !== runner ||
        data.repo !== process.env.CVL_REPO_ID || data.head_sha !== process.env.CVL_HEAD_SHA ||
        !Array.isArray(data.entries) || data.entries.length > 10000) return
    const ids = new Map()
    const approved = new Set()
    for (const entry of data.entries) {
      if (!hasFields(entry, ['native_id', 'test_id']) ||
          typeof entry.native_id !== 'string' || !entry.native_id.length ||
          Buffer.byteLength(entry.native_id) > 8192 || typeof entry.test_id !== 'string' ||
          !/^civ_[0-9a-f]{32}$/.test(entry.test_id) ||
          ids.has(entry.native_id) || approved.has(entry.test_id)) return
      ids.set(entry.native_id, entry.test_id)
      approved.add(entry.test_id)
    }
    return { repo: data.repo, head_sha: data.head_sha, ids }
  } catch {
    // A private input, including parser errors, must never reach runner output.
  } finally {
    if (fd !== undefined) {
      try { fs.closeSync(fd) } catch { /* Best effort. */ }
    }
  }
}

module.exports = { loadIdMap }
