const test = require('node:test')
const assert = require('node:assert/strict')

// One synthetic, partially observed execution. Identifiers are internal-only.
const capture = {
  run: 'SYN-RUN-688', attempt: 'SYN-ATTEMPT-688', job: 'SYN-JOB-688',
  seconds: 13, priced: false
}
const forbidden = [capture.run, capture.attempt, capture.job]

// Test-only model of the public boundary for this single-row fixture.
function serialize(row) {
  if (!Number.isSafeInteger(row.seconds) || row.seconds < 0) {
    return { text: '', json: '', diagnostic: 'invalid duration' }
  }
  const priced = row.priced ? '1/1' : '0/1'
  return {
    text: [
      'Cohort: partial', 'Observed rows: 1', 'Full cohort total: unknown',
      `Observed seconds: ${row.seconds}`, 'Full duration (seconds): unknown',
      'Actual billing: unknown', 'Timed among observed rows: 1/1',
      `Priced among observed rows: ${priced}`, ''
    ].join('\n'),
    json: JSON.stringify({
      cohort: 'partial', observed_rows: 1, full_cohort_total: null,
      observed_seconds: row.seconds, full_duration_seconds: null, actual_billing: null,
      timed_among_observed_rows: '1/1', priced_among_observed_rows: priced
    }),
    diagnostic: ''
  }
}

// A failing check identifies the sink only. Never include artifact bytes in an error.
function inspect(sink, bytes) {
  if (forbidden.some(id => bytes.includes(id))) throw new Error('identifier in ' + sink)
  if (sink === 'json' && bytes) {
    let object
    try { object = JSON.parse(bytes) } catch { throw new Error('invalid json') }
    if (forbidden.some(id => JSON.stringify(object).includes(id))) throw new Error('identifier in json')
  }
}

const expectedText = `Cohort: partial
Observed rows: 1
Full cohort total: unknown
Observed seconds: 13
Full duration (seconds): unknown
Actual billing: unknown
Timed among observed rows: 1/1
Priced among observed rows: 0/1
`
const expectedJSON = {
  cohort: 'partial', observed_rows: 1, observed_seconds: 13,
  full_cohort_total: null, full_duration_seconds: null, actual_billing: null,
  timed_among_observed_rows: '1/1', priced_among_observed_rows: '0/1'
}

test('partial capture produces independently expected text and JSON', () => {
  const output = serialize(capture)
  for (const [sink, bytes] of Object.entries(output)) inspect(sink, bytes)
  assert.equal(output.text, expectedText)
  assert.deepEqual(JSON.parse(output.json), expectedJSON)
  assert.equal(output.diagnostic, '')
})

test('malformed private input yields empty views and fixed diagnostic', () => {
  const output = serialize({ ...capture, seconds: capture.job })
  for (const [sink, bytes] of Object.entries(output)) inspect(sink, bytes)
  assert.deepEqual(output, { text: '', json: '', diagnostic: 'invalid duration' })
})

for (const sink of ['text', 'json', 'diagnostic']) {
  test('detects an isolated leak in ' + sink, () => {
    for (const id of forbidden) {
      const output = serialize(capture)
      if (sink === 'json') {
        output.json = JSON.stringify({ ...JSON.parse(output.json), [id]: true })
          .replace(id, '\\u0053' + id.slice(1))
      } else {
        output[sink] += id
      }
      for (const [name, bytes] of Object.entries(output)) {
        if (name === sink) {
          assert.throws(() => inspect(name, bytes), { message: 'identifier in ' + name })
        } else {
          inspect(name, bytes)
        }
      }
    }
  })
}

function checkJsonSink(json, expectedError) {
  const output = { ...serialize(capture), json }
  const check = () => inspect('json', output.json)
  if (expectedError) assert.throws(check, { message: expectedError })
  else assert.doesNotThrow(check)

  inspect('text', output.text)
  inspect('diagnostic', output.diagnostic)
  assert.equal(output.text, expectedText)
  assert.equal(output.diagnostic, '')
}

for (const [location, nested] of [
  ['object key', id => ({ details: { [id]: true } })],
  ['object value', id => ({ details: { label: id } })],
  ['array element', id => ({ rows: [null, [id]] })]
]) {
  test('rejects literal and escaped identifiers in a nested JSON ' + location, () => {
    for (const id of forbidden) {
      const payload = nested(id)
      const literal = JSON.stringify(payload)
      const escaped = literal.replaceAll('-', '\\u002d')
      assert.ok(!escaped.includes(id))
      assert.deepEqual(JSON.parse(escaped), payload)
      checkJsonSink(literal, 'identifier in json')
      checkJsonSink(escaped, 'identifier in json')
    }
  })
}

test('accepts nested JSON with identifier near-matches', () => {
  const rows = forbidden.map(id => ({ [id.slice(0, -1)]: id.slice(1) }))
  checkJsonSink(JSON.stringify({ rows }).replaceAll('-', '\\u002d'))
})

test('reports malformed nested JSON with a fixed diagnostic', () => {
  checkJsonSink('{"rows":[{"label":"partial"}]', 'invalid json')
})
