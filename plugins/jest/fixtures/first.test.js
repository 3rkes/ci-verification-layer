describe('fixture', () => {
  test.concurrent('same name', () => expect(2 + 2).toBe(4))
})
test.each(['synthetic-private-canary'])('conditional %s', (_value) => expect(process.env.FIXTURE_FAIL).toBe('0'))
test.skip('skipped', () => {})
test.todo('unfinished')

if (process.env.FIXTURE_RETRY === '1') {
  let calls = 0
  if (typeof jest !== 'undefined') jest.retryTimes(1)
  test('retry once', () => expect(++calls).toBe(2))
}

test('ambiguous', () => {})
test('ambiguous', () => {})
test('unmapped', () => {})
