# Synthetic waste-report stop receipt

This offline fixture compares two simulated collections that each stop after two pages and seven observed runs. One reaches a deadline and the other reaches a quota. Both retain the same partial counts. Only the fixed reason differs. The counts describe observations through the stop and imply no total collection size.

`stopReceipt` accepts synthetic records. It emits only the two normalized counts, a reason (`deadline`, `quota`, or `unknown`), and timing. Each count accepts a nonnegative safe integer, including zero. An invalid or absent count becomes `null` independently of its partner.

The caller supplies start and end ticks from the same simulated clock in whole milliseconds. Both must be nonnegative safe integers, with end at or after start. Ticks 40 and 65 yield `{ state: 'simulated', elapsedMs: 25 }` for either stop reason. Reversing the ticks yields `{ state: 'unknown', elapsedMs: null }` and preserves both counts. The fixture reads no system clock and makes no network requests.

## Reproduce
