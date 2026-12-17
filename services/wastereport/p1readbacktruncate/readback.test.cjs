const test = require('node:test')
const assert = require('node:assert/strict')
const fs = require('node:fs')
const { tmpdir } = require('node:os')
const { join } = require('node:path')
const { createHash } = require('node:crypto')

const formats = ['txt', 'json']
const digest = bytes => createHash('sha256').update(bytes).digest('hex')

function stage(root, generation, source) {
  const dir = join(root, generation)
  fs.mkdirSync(dir)
  const bytes = {
    txt: Buffer.from('observed=' + source.observed + '\n'),
    json: Buffer.from(JSON.stringify(source) + '\n')
  }
  const receipts = {}
  for (const format of formats) {
    fs.writeFileSync(join(dir, format), bytes[format])
    receipts[format] = { generation, format, digest: digest(bytes[format]) }
  }
  return receipts
}

function accept(root, generation, receipts, expected, rename = fs.renameSync) {
  for (const format of formats) {
    const bytes = fs.readFileSync(join(root, generation, format))
    const receipt = receipts[format]
    if (receipt.generation !== generation || receipt.format !== format ||
        receipt.digest !== digest(bytes) || !bytes.equals(expected[format])) {
      throw new Error('reopened ' + format + ' mismatch')
    }
  }
  const next = join(root, 'next')
  fs.symlinkSync(generation, next)
  try {
    rename(next, join(root, 'current'))
  } catch (error) {
    try {
      fs.unlinkSync(next)
    } catch {
      // Cleanup must not mask the original rename failure.
    }
    throw error
  }
}

// Independent source expectations for the two synthetic generations.
const oldPair = { txt: Buffer.from('observed=2\n'), json: Buffer.from('{"observed":2}\n') }
const newPair = { txt: Buffer.from('observed=7\n'), json: Buffer.from('{"observed":7}\n') }

function fixture(t) {
  const root = fs.mkdtempSync(join(tmpdir(), 'synthetic-p1-'))
  t.after(() => fs.rmSync(root, { recursive: true, force: true }))
  accept(root, 'previous', stage(root, 'previous', { observed: 2 }), oldPair)
  return { root, receipts: stage(root, 'candidate', { observed: 7 }) }
}

function checkCurrent(root, generation, pair) {
  assert.equal(fs.readlinkSync(join(root, 'current')), generation)
  for (const format of formats) {
    assert.deepEqual(fs.readFileSync(join(root, 'current', format)), pair[format])
  }
}

test('synthetic healthy reopened pair replaces previous pair', t => {
  const { root, receipts } = fixture(t)
  accept(root, 'candidate', receipts, newPair)
  checkCurrent(root, 'candidate', newPair)
})

test('failed pointer rename preserves current and permits retry', t => {
  const { root, receipts } = fixture(t)
  const next = join(root, 'next')
  const failure = new Error('injected rename failure')
  function failRename(from, to) {
    assert.equal(from, next)
    assert.equal(to, join(root, 'current'))
    assert.equal(fs.readlinkSync(from), 'candidate')
    throw failure
  }

  assert.throws(() => accept(root, 'candidate', receipts, newPair, failRename),
    error => error === failure)
  checkCurrent(root, 'previous', oldPair)
  for (const format of formats) {
    assert.deepEqual(fs.readFileSync(join(root, 'candidate', format)), newPair[format])
  }
  assert.equal(fs.lstatSync(next, { throwIfNoEntry: false }), undefined)

  accept(root, 'candidate', receipts, newPair)
  checkCurrent(root, 'candidate', newPair)
  assert.equal(fs.lstatSync(next, { throwIfNoEntry: false }), undefined)
})

test('failed link creation leaves a pre-existing next pointer untouched', t => {
  const { root, receipts } = fixture(t)
  const next = join(root, 'next')
  fs.symlinkSync('previous', next)
  assert.throws(() => accept(root, 'candidate', receipts, newPair),
    { code: 'EEXIST', syscall: 'symlink' })
  assert.equal(fs.readlinkSync(next), 'previous')
  checkCurrent(root, 'previous', oldPair)
})

test('synthetic final newline deletion preserves JSON but fails the byte receipt', t => {
  const { root, receipts } = fixture(t)
  const path = join(root, 'candidate', 'json')
  assert.deepEqual(fs.readFileSync(path), newPair.json)
  fs.truncateSync(path, newPair.json.length - 1)
  assert.deepEqual(JSON.parse(fs.readFileSync(path)), { observed: 7 })
  assert.throws(() => accept(root, 'candidate', receipts, newPair),
    { message: 'reopened json mismatch' })
  checkCurrent(root, 'previous', oldPair)
})

test('synthetic missing closing brace makes JSON invalid and retains previous pair', t => {
  const { root, receipts } = fixture(t)
  checkCurrent(root, 'previous', oldPair)
  const path = join(root, 'candidate', 'json')
  assert.deepEqual(fs.readFileSync(path), newPair.json)
  fs.truncateSync(path, newPair.json.length - 2)
  const reopened = fs.readFileSync(path)
  assert.deepEqual(reopened, Buffer.from('{"observed":7'))
  assert.throws(() => JSON.parse(reopened), SyntaxError)
  assert.throws(() => accept(root, 'candidate', receipts, newPair),
    { message: 'reopened json mismatch' })
  checkCurrent(root, 'previous', oldPair)
})

for (const format of formats) {
  const invalid = {
    generation: 'previous',
    format: format === 'txt' ? 'json' : 'txt',
    digest: digest(oldPair[format])
  }
  for (const [field, value] of Object.entries(invalid)) {
    test(`synthetic ${format} rejects wrong receipt ${field} and accepts clean retry`, t => {
      const { root, receipts } = fixture(t)
      const faulty = { ...receipts, [format]: { ...receipts[format], [field]: value } }
      assert.throws(() => accept(root, 'candidate', faulty, newPair),
        { message: 'reopened ' + format + ' mismatch' })
      checkCurrent(root, 'previous', oldPair)
      for (const role of formats) {
        assert.deepEqual(fs.readFileSync(join(root, 'candidate', role)), newPair[role])
      }
      accept(root, 'candidate', receipts, newPair)
      checkCurrent(root, 'candidate', newPair)
    })
  }

  test(`synthetic ${format} rejects wrong value with matching digest and accepts clean retry`, t => {
    const { root, receipts } = fixture(t)
    const path = join(root, 'candidate', format)
    const wrong = Buffer.from(format === 'txt' ? 'observed=8\n' : '{"observed":8}\n')
    fs.writeFileSync(path, wrong)
    const matching = { ...receipts, [format]: { ...receipts[format], digest: digest(wrong) } }
    assert.throws(() => accept(root, 'candidate', matching, newPair),
      { message: 'reopened ' + format + ' mismatch' })
    checkCurrent(root, 'previous', oldPair)
    fs.writeFileSync(path, newPair[format])
    accept(root, 'candidate', receipts, newPair)
    checkCurrent(root, 'candidate', newPair)
  })

  test(`synthetic missing ${format} preserves previous pair, leaves no next pointer and accepts clean retry`, t => {
    const { root, receipts } = fixture(t)
    const path = join(root, 'candidate', format)
    const next = join(root, 'next')
    checkCurrent(root, 'previous', oldPair)
    fs.unlinkSync(path)
    assert.throws(() => accept(root, 'candidate', receipts, newPair),
      { code: 'ENOENT', syscall: 'open', path })
    checkCurrent(root, 'previous', oldPair)
    assert.equal(fs.lstatSync(next, { throwIfNoEntry: false }), undefined)

    fs.writeFileSync(path, newPair[format])
    accept(root, 'candidate', receipts, newPair)
    checkCurrent(root, 'candidate', newPair)
    assert.equal(fs.lstatSync(next, { throwIfNoEntry: false }), undefined)
  })
}
