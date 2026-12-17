const test = require('node:test')
const assert = require('node:assert/strict')
const { execFileSync } = require('node:child_process')
const { report, render } = require('./report.cjs')

test('both CLI formats bind the partial headline and minutes to the same scope and identities', () => {
  const run = (...args) => execFileSync(process.execPath, [require.resolve('./report.cjs'), ...args], { encoding: 'utf8' })
  const json = JSON.parse(run('--json'))
  assert.deepEqual(json, {
    scope: 's01', expectedGroups: 3, observedGroups: 2, status: 'partial', totalMinutes: null,
    groups: [
      { workflow: 'w01', minutes: 7, status: 'observed' },
      { workflow: 'w02', minutes: 0, status: 'observed' },
      { workflow: 'w03', minutes: null, status: 'unresolved' }
    ]
  })
  assert.equal(run(), render(json) + '\n')
  assert.equal(render(json), [
    'Scope s01 | partial | expected groups 3 | observed groups 2',
    'w01 | observed | minutes 7', 'w02 | observed | minutes 0',
    'w03 | unresolved | minutes unknown', 'Total minutes unknown'
  ].join('\n'))
})

const known = { scope: 's01', workflow: 'w02', minutes: 0 }
const positive = { scope: 's01', workflow: 'w01', minutes: 7 }

for (const [name, rows] of [
  ['same-subtotal substitution', [{ ...positive, workflow: 'w03' }]],
  ['duplicate evidence', [positive, positive]],
  ['foreign workflow', [{ ...positive, workflow: 'w04' }]],
  ['foreign scope', [{ ...positive, scope: 's02' }]],
  ['inconsistent subtotal', [{ ...positive, minutes: 6 }]]
]) {
  test(name + ' leaves only the unrelated measured zero', () => {
    const result = report(undefined, [known, ...rows])
    assert.deepEqual(result.groups.map(row => row.minutes), [null, 0, null])
    assert.equal(result.expectedGroups, 3)
    assert.equal(result.observedGroups, 1)
    assert.equal(result.totalMinutes, null)
    assert.equal(result.status, 'partial')
  })
}

for (const [name, proof] of [
  ['duplicate', { scope: 's01', workflows: ['w01', 'w01', 'w03'] }],
  ['foreign', { scope: 's01', workflows: ['w01', 'w02', 'w04'] }],
  ['short', { scope: 's01', workflows: ['w01', 'w02'] }],
  ['wrong scope', { scope: 's02', workflows: ['w01', 'w02', 'w03'] }]
]) {
  test(name + ' roster proof withholds the exact headline and preserves known evidence', () => {
    const result = report(proof)
    assert.equal(result.expectedGroups, null)
    assert.equal(result.observedGroups, 2)
    assert.deepEqual(result.groups.map(row => row.minutes), [7, 0, null])
    assert.match(render(result), /^Scope s01 \| partial \| expected groups unknown \| observed groups 2\n/)
    assert.equal(result.totalMinutes, null)
  })
}

function* permutations(rows) {
  if (!rows.length) yield []
  for (const [index, row] of rows.entries()) {
    for (const rest of permutations(rows.filter((_, i) => i !== index))) {
      yield [row, ...rest]
    }
  }
}

for (const [name, proof, expectedGroups] of [
  ['valid', { scope: 's01', workflows: ['w01', 'w02', 'w03'] }, 3],
  ['reordered', { scope: 's01', workflows: ['w03', 'w01', 'w02'] }, 3],
  ['inconsistent', { scope: 's01', workflows: ['w02', 'w01', 'w02'] }, null]
]) {
  for (const [scenario, extra, first, second, observedGroups, lines] of [
    ['foreign lookalikes preserve both observations', [], 7, 0, 2,
      ['w01 | observed | minutes 7', 'w02 | observed | minutes 0']],
    ['disputed positive preserves measured zero', [{ ...positive, minutes: 0 }], null, 0, 1,
      ['w01 | unresolved | minutes unknown', 'w02 | observed | minutes 0']],
    ['disputed zero preserves measured positive', [{ ...known, minutes: 7 }], 7, null, 1,
      ['w01 | observed | minutes 7', 'w02 | unresolved | minutes unknown']]
  ]) {
    test(name + ' roster in every claim order: ' + scenario, () => {
      const claims = [
        positive, known, ...extra,
        { ...positive, scope: 's02' }, { ...known, scope: 's02' }
      ]
      for (const rows of permutations(claims)) {
        const result = report(proof, rows)
        assert.deepEqual(result, {
          scope: 's01', expectedGroups, observedGroups, status: 'partial', totalMinutes: null,
          groups: [
            { workflow: 'w01', minutes: first, status: first === null ? 'unresolved' : 'observed' },
            { workflow: 'w02', minutes: second, status: second === null ? 'unresolved' : 'observed' },
            { workflow: 'w03', minutes: null, status: 'unresolved' }
          ]
        }, JSON.stringify(rows))
        assert.equal(render(result), [
          `Scope s01 | partial | expected groups ${expectedGroups ?? 'unknown'} | observed groups ${observedGroups}`,
          ...lines, 'w03 | unresolved | minutes unknown', 'Total minutes unknown'
        ].join('\n'), JSON.stringify(rows))
      }
    })
  }
}

test('complete roster evidence leaves only the disputed workflow unresolved', () => {
  // The fixture keeps evidence private. Extend only a fresh module instance.
  const filename = require.resolve('./report.cjs')
  const source = require('node:fs').readFileSync(filename, 'utf8')
  const initialize = require('node:vm').compileFunction(
    source + '\nevidence.push(thirdObservation)',
    ['module', 'require', 'thirdObservation'], { filename }
  )
  const fixture = { exports: {} }
  initialize(fixture, require, { scope: 's01', workflow: 'w03', minutes: 11 })

  const proof = { scope: 's01', workflows: ['w01', 'w02', 'w03'] }
  const claims = [
    positive, { ...positive, minutes: 0 }, known,
    { scope: 's01', workflow: 'w03', minutes: 11 },
    { ...known, scope: 's02' }
  ]
  for (const rows of permutations(claims)) {
    const result = fixture.exports.report(proof, rows)
    assert.deepEqual(result, {
      scope: 's01', expectedGroups: 3, observedGroups: 2, status: 'partial', totalMinutes: null,
      groups: [
        { workflow: 'w01', minutes: null, status: 'unresolved' },
        { workflow: 'w02', minutes: 0, status: 'observed' },
        { workflow: 'w03', minutes: 11, status: 'observed' }
      ]
    }, JSON.stringify(rows))
    assert.equal(render(result), [
      'Scope s01 | partial | expected groups 3 | observed groups 2',
      'w01 | unresolved | minutes unknown',
      'w02 | observed | minutes 0',
      'w03 | observed | minutes 11',
      'Total minutes unknown'
    ].join('\n'), JSON.stringify(rows))
  }
})
