# Synthetic invocation-pair proof

Issue [#683](https://github.com/3rkes/ci-verification-layer/issues/683) asks whether an old receipt can reach accounting when two invocations have identical observations. This folder models the decision in memory. Its objects and symbols are local test values. Design context is [#655](https://github.com/3rkes/ci-verification-layer/issues/655) and [#667](https://github.com/3rkes/ci-verification-layer/pull/667), with project rules at [963b64a](https://github.com/3rkes/ci-verification-layer/tree/963b64ac7cd5a4301f150ea1ff37e120350ff167).

The caller supplies the current invocation independently. The synthetic reader and independent recount each carry the invocation they observed. Both must match the caller before the accounting callback receives the subtotal. Each test creates its own accounting spy. Both invocations use the same immutable repository ID, half-open 30-day UTC interval, 42-second subtotal, start instant and elapsed duration. The test reads no clock. The symbols model evidence already bound by trusted fixture construction; they do not authenticate persisted receipts or prove provider coverage.

A matching current pair calls accounting once with `42`. Replaying the entire earlier pair, mixing either earlier half into a current pair, or omitting a binding leaves accounting untouched. A separate case checks that two mutually consistent receipts still fail under a third caller invocation.

From the repository root with Node.js 22 and npm, run `npm --prefix adapters/ci/p1invocationpairproof test`. No installation step is needed.
