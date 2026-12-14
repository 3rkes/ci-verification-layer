import assert from 'node:assert/strict';
import test from 'node:test';
import { issue } from './scope.mjs';

function requestFixture() {
  return { repoId: 'fictional:amber-river', startNs: 1800000000000000000n, endNs: 1802592000000000000n };
}

const cases = [
  ['exact repository and endpoints', 'fictional:amber-river', 1800000000000000000n, 1802592000000000000n, true, 1],
  ['repository words reversed at equal duration', 'fictional:river-amber', 1800000000000000000n, 1802592000000000000n, false, 0],
  ['repository word value changed at equal duration', 'fictional:amber-lake', 1800000000000000000n, 1802592000000000000n, false, 0],
  ['start one nanosecond later', 'fictional:amber-river', 1800000000000000001n, 1802592000000000000n, false, 0],
  ['end one nanosecond earlier', 'fictional:amber-river', 1800000000000000000n, 1802591999999999999n, false, 0],
  ['both endpoints shifted at equal duration', 'fictional:amber-river', 1800000000000000001n, 1802592000000000001n, false, 0]
];

for (const [name, repoId, startNs, endNs, accepted, calls] of cases) {
  test(name, (t) => {
    const account = t.mock.fn();
    const receive = issue(requestFixture(), account);
    assert.equal(receive({ repoId, startNs, endNs }), accepted);
    assert.equal(account.mock.callCount(), calls);
  });
}

test('issuance snapshots the scope before the request object is reused', (t) => {
  const request = requestFixture();
  const account = t.mock.fn();
  const receive = issue(request, account);
  request.repoId = 'fictional:river-amber';
  request.startNs = 1800000000000000001n;
  request.endNs = 1802592000000000001n;
  assert.equal(receive(request), false);
  assert.equal(account.mock.callCount(), 0);
  assert.equal(receive({ repoId: 'fictional:amber-river', startNs: 1800000000000000000n, endNs: 1802592000000000000n }), true);
  assert.equal(account.mock.callCount(), 1);
});
