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
  if (typeof row.priced !== 'boolean') {
    return { text: '', json: '', diagnostic: 'invalid pricing' }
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

function validatedJson(bytes) {
  try {
    if (typeof bytes !== 'string') throw new TypeError()
    const document = JSON.parse(bytes)
    // JSON.parse checks grammar but collapses repeated names. Walk the original
    // tokens, consuming whole strings so punctuation inside them has no effect.
    const scopes = []
    for (const [token, key, colon] of bytes.matchAll(/("(?:[^"\\]|\\.)*")(\s*:)?|[{}]/g)) {
      if (token === '{') scopes.push(new Set())
      else if (token === '}') scopes.pop()
      else if (colon) {
        const name = JSON.parse(key)
        const names = scopes.at(-1)
        if (names.has(name)) throw new Error()
        names.add(name)
      }
    }
    return JSON.stringify(document)
  } catch {
    throw new Error('invalid json')
  }
}

// A failing check identifies the sink only. Never include artifact bytes in an error.
function inspect(sink, bytes) {
  const content = sink === 'json' ? validatedJson(bytes) : bytes
  if (forbidden.some(id => content.includes(id))) throw new Error('identifier in ' + sink)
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
  // A refusal emits no JSON document.
  inspect('text', output.text)
  inspect('diagnostic', output.diagnostic)
  assert.deepEqual(output, { text: '', json: '', diagnostic: 'invalid duration' })
})

test('partial views require explicit boolean pricing evidence', () => {
  const { priced: omitted, ...unpricedRow } = capture
  const invalid = [null, 0, 1, 'false', capture.job, { label: capture.job }]
  for (const row of [unpricedRow, ...invalid.map(priced => ({ ...capture, priced }))]) {
    const output = serialize(row)
    inspect('text', output.text)
    inspect('diagnostic', output.diagnostic)
    if (output.json !== '') inspect('json', output.json)
    assert.deepEqual(output, { text: '', json: '', diagnostic: 'invalid pricing' })
  }

  const bothInvalid = serialize({ ...capture, seconds: -1, priced: null })
  assert.deepEqual(bothInvalid, { text: '', json: '', diagnostic: 'invalid duration' })

  for (const seconds of [0, 13]) {
    for (const [priced, coverage] of [[true, '1/1'], [false, '0/1']]) {
      const output = serialize({ ...capture, seconds, priced })
      for (const [sink, bytes] of Object.entries(output)) inspect(sink, bytes)
      assert.equal(output.text, expectedText
        .replace('Observed seconds: 13', `Observed seconds: ${seconds}`)
        .replace('Priced among observed rows: 0/1', `Priced among observed rows: ${coverage}`))
      assert.deepEqual(JSON.parse(output.json), {
        ...expectedJSON, observed_seconds: seconds, priced_among_observed_rows: coverage
      })
      assert.equal(output.diagnostic, '')
    }
  }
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

test('rejects ambiguous JSON with a fixed diagnostic', () => {
  for (const json of [
    '', '  ', '{"count":1,"count":2}',
    '{"rows":[{"label":1,"\\u006cabel" : 2}]}',
    '{"a":{},"a":[]}', '{} []'
  ]) checkJsonSink(json, 'invalid json')
})

test('accepts independent JSON member scopes and quoted punctuation', () => {
  checkJsonSink(JSON.stringify({ rows: [{ label: '"a": {}, \\' }, { label: 'partial' }] }))
})

test('detects an ordinary synthetic JSON marker', () => {
  checkJsonSink(JSON.stringify({ label: capture.job }), 'identifier in json')
})
