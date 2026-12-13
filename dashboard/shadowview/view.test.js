import { test } from 'node:test'
import assert from 'node:assert/strict'
import { execFileSync } from 'node:child_process'
import { fixtures } from './fixtures.ts'
import { render } from './view.ts'

function preview(name) {
  return execFileSync(process.execPath, ['--experimental-strip-types', 'preview.ts', name], { encoding: 'utf8' })
}

test('complete fixture shows every metric and both failures in one PR', () => {
  const html = preview('complete')
  for (const value of ['Complete', '18 min', '2 misses / 5 compared PRs', '125 ms', '310 ms',
    '1 / 5 PRs', 'PR #12 · cart total', 'PR #12 · discount rounding', 'Shadow']) {
    assert.ok(html.includes(value), value)
  }
  assert.match(html, /Measured minutes saved<\/dt><dd>Unknown/)
  assert.doesNotMatch(html, /<(?:button|form|input)\b/i)
})

test('partial comparison retains each observed failure without claiming a rate', () => {
  const html = preview('partial')
  assert.match(html, /Partial/)
  assert.match(html, /Miss rate<\/dt><dd>Unknown/)
  assert.match(html, /cart total/)
  assert.match(html, /discount rounding/)
  assert.match(html, /fallback share<\/dt><dd>Unknown/)
  assert.match(render({ ...fixtures.partial, comparedPRs: 5 }), /Miss rate<\/dt><dd>Unknown/)
})

test('missing evidence stays unknown, including settings', () => {
  const html = preview('missing')
  assert.match(html, /Missing/)
  assert.equal(html.match(/<dd>Unknown<\/dd>/g).length, 7)
  assert.match(html, /No miss records available/)
})

test('observed zero differs from absent and empty denominators', () => {
  const zero = { ...fixtures.complete, misses: [], fallbackPRs: 0, measuredMinutes: 0 }
  const html = render(zero)
  assert.match(html, /0 misses \/ 5 compared PRs/)
  assert.match(html, /0 \/ 5 PRs/)
  assert.match(html, /Measured minutes saved<\/dt><dd>0 min/)
  for (const denominator of [null, 0]) {
    const empty = render({ ...zero, comparedPRs: denominator, totalPRs: denominator })
    assert.match(empty, /Miss rate<\/dt><dd>Unknown/)
    assert.match(empty, /fallback share<\/dt><dd>Unknown/)
  }
})

test('identifiers render as text, including repeated missed events', () => {
  const event = { pr: 2, test: '<x>&' }
  const html = render({ ...fixtures.partial, misses: [event, event] })
  assert.equal(html.match(/PR #2 · &lt;x&gt;&amp;/g).length, 2)
})
