// Both JS runners use globals in this synthetic fixture.
describe('suite', () => {
  test('(a+b)[1].$', () => {});
  test('(a+b)[1].$ extra', () => { throw new Error('unexpected selection'); });
});
