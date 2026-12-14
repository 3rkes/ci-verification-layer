# Issued scope control

This offline harness checks one fictional immutable repository ID and one half-open UTC interval `[start, end)` before calling a fake accounting function. The interval uses integer nanoseconds since the Unix epoch. `issue` snapshots all three values when the request is issued. The later response supplies only the observed scope. These field names are local to the fixture.

For `fictional:amber-river` and `[1800000000000000000, 1802592000000000000)`, an independently constructed exact response reaches accounting once. The same interval for `fictional:river-amber` or `fictional:amber-lake` reaches accounting zero times. Changing either endpoint by one nanosecond also yields zero calls. A separate test mutates the request object after issuance to check which values remain authoritative.

From the repository root with Node.js 22, run `npm --prefix adapters/ci/p1scopeorigin test`. No install step is needed.

Scope references: [issue 679](https://github.com/3rkes/ci-verification-layer/issues/679), [scope handoff design](https://github.com/3rkes/ci-verification-layer/pull/656), and [acquisition design](https://github.com/3rkes/ci-verification-layer/pull/667).
