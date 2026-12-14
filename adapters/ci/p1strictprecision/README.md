# Synthetic UTC precision control

This offline fixture for [issue #693](https://github.com/3rkes/ci-verification-layer/issues/693) checks membership in one 30-day half-open interval. Its local grammar accepts four-digit Gregorian years, uppercase `T` and `Z`, whole seconds from 00 through 59, and an optional fraction of one through nine ASCII digits. After validation, right-padding the fraction to nine digits gives every instant a fixed-width key whose lexical order is chronological. No epoch integer conversion is needed.

The lower bound is `2024-02-01T00:00:00.000000001Z`. The upper bound is `2024-03-02T00:00:00.000000001Z`. The fixture sets both bounds one nanosecond past midnight so millisecond truncation would change membership at both ends.

| Synthetic UTC input | Position | Expected result | Parser calls |
| --- | --- | --- | ---: |
| `2024-02-01T00:00:00.000000000Z` | Lower minus 1 ns | Outside | 1 |
| `2024-02-01T00:00:00.000000001Z` | Exact lower | Inside | 1 |
| `2024-03-02T00:00:00.000000000Z` | Upper minus 1 ns | Inside | 1 |
| `2024-03-02T00:00:00.000000001Z` | Exact upper | Outside | 1 |
| `2024-03-02T00:00:00.0000000009Z` | Ten digits with an in-window nine-digit prefix | Reject | 0 |
| `2024-02-01T00:00:00.0000000010Z` | Ten digits with a trailing zero | Reject | 0 |

The call count covers the candidate only. Rejection indicates an invalid input, separate from a valid instant outside the window.

From the repository root with Node.js 22, run `npm --prefix adapters/ci/p1strictprecision test`. The suite uses fixed synthetic literals and the Node.js standard library. Project context is pinned to [963b64a](https://github.com/3rkes/ci-verification-layer/tree/963b64ac7cd5a4301f150ea1ff37e120350ff167).
