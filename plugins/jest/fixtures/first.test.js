describe('fixture', () => {
  test('same name', () => expect(2 + 2).toBe(4))
})
test('conditional', () => expect(process.env.FIXTURE_FAIL).toBe('0'))
test.skip('skipped', () => {})
test.todo('unfinished')
