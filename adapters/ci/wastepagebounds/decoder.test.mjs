import assert from 'node:assert/strict'
import test from 'node:test'
import { observePages } from './decoder.mjs'

function fake(text) {
  const body = Buffer.from(text)
  return {
    bytes: 0, closes: 0, requests: [],
    read(view) {
      assert.equal(this.closes, 0)
      this.requests.push(view.length)
      const n = body.copy(view, 0, this.bytes, this.bytes + Math.min(6, view.length))
      this.bytes += n
      return n
    },
    close() { this.closes++ }
  }
}

// First page is independently observed in every row, including every failure.
for (const [name, body, limit, bytes, requests, expected] of [
  ['exactly at limit succeeds', '{"ids":[2]}', 11, 11, [12,6,1], [2]],
  ['valid empty page is observed', '{"ids":[]}', 11, 10, [12,6,2], []],
  ['one byte over fails', '{"ids":[2]} ', 11, 12, [12,6], 'OVER_LIMIT'],
  ['long body stops after detection byte', '{"ids":[2]}     ', 11, 12, [12,6], 'OVER_LIMIT'],
  ['truncated body is partial', '{"ids":[2]', 11, 10, [12,6,2], 'INVALID_BODY'],
  ['trailing JSON value is partial', '{"ids":[]} 0', 12, 12, [13,7,1], 'TRAILING_VALUE'],
  ['wrong schema is partial', '{"ids":"raw"}', 13, 13, [14,8,2,1], 'WRONG_SCHEMA'],
  ['duplicate ids ending empty are partial', '{"ids":[2],"ids":[]}', 20, 20, [21,15,9,3,1], 'WRONG_SCHEMA'],
  ['duplicate ids ending nonempty are partial', '{"ids":[],"ids":[2]}', 20, 20, [21,15,9,3,1], 'WRONG_SCHEMA'],
  ['escaped duplicate ids ending empty are partial', '{"ids":[2],"\\u0069ds":[]}', 25, 25, [26,20,14,8,2,1], 'WRONG_SCHEMA'],
  ['single escaped ids member is observed', '{"\\u0069ds":[2]}', 16, 16, [17,11,5,1], [2]],
  ['zero-byte body is partial', '', 11, 0, [12], 'INVALID_BODY']
]) {
  test(name, () => {
    const first = fake('{"ids":[1]}')
    const page = fake(body)
    const later = fake('{"ids":[3]}')
    const failed = typeof expected === 'string'
    const result = observePages(failed ? [first,page,later] : [first,page], limit)
    assert.deepEqual(result, failed ? { status:'partial', code:expected, pages:[[1]] }
      : { status:'observed', pages:[[1],expected] })
    assert.deepEqual([first.bytes,first.closes], [11,1])
    assert.deepEqual([page.bytes,page.closes,page.requests], [bytes,1,requests])
    assert.deepEqual([later.bytes,later.closes,later.requests], [0,0,[]])
  })
}

test('absent page preserves prior evidence', () => {
  const first = fake('{"ids":[1]}')
  assert.deepEqual(observePages([first,null], 11), {status:'partial',code:'MISSING_PAGE',pages:[[1]]})
  assert.deepEqual([first.bytes,first.closes], [11,1])
  assert.deepEqual(observePages([], 11), {status:'partial',code:'MISSING_PAGE',pages:[]})
})

test('invalid byte ceilings consume no source', () => {
  for (const limit of [0,-1,1.5,4097,Infinity,'11']) {
    const page = fake('{"ids":[]}')
    assert.deepEqual(observePages([page],limit), {status:'partial',code:'INVALID_LIMIT',pages:[]})
    assert.deepEqual([page.bytes,page.closes,page.requests], [0,0,[]])
  }
})
