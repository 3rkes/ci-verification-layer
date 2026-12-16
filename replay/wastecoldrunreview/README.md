# Cold-run time accounting review

Offline design review for [#639](https://github.com/3rkes/ci-verification-layer/issues/639).
All timestamps and durations below are synthetic. Verification is by inspection.

## Acceptance boundary

The [product requirement](../../docs/product.md#1-waste-report) and
[D13](../../docs/decisions.md#d13--waste-report-first-shadow-mode-second)
require a correct report covering at least 30 days in under 15 minutes,
without changing CI. The timing condition is strictly `elapsedMs < 900000`.

Start one monotonic clock at invocation, before initialization, scope
validation, discovery or acquisition. Use fresh inputs. Include traversal,
waiting, retries, normalization, reader and accounting work, rendering,
both durable output writes and final verification. Keep the same clock
and invocation identity throughout. Stop only after the last required
output has been verified.

An already completed connection setup can be recorded separately.
Any setup or acquisition performed after invocation consumes the budget.
A prepared capture cannot establish cold-run time.

## Synthetic timeline

Use one fixed synthetic 30-day UTC interval and the same expected output
content for both cases. Assume complete traversal, correct accounting
and successful durable writes and readbacks solely to isolate timing.
Each column describes a separate invocation. Values are cumulative
integer milliseconds on that invocation's monotonic clock.

| Event | A — complete clock | B — late clock claim |
|---|---:|---:|
| Cold invocation starts | 0 | 0 |
| Initialization and scope validation complete | 10000 | 10000 |
| Acquisition and traversal complete | 100000 | 100000 |
| Normalization complete | 300000 | 400000 |
| Reader and accounting complete | 700000 | 800000 |
| Renderer completes text and JSON | 850000 | 950000 |
| Text write durable | 880000 | 980000 |
| JSON write durable | 899990 | 999990 |
| Text readback verified | 899991 | 999991 |
| JSON readback verified and invocation ends | 899999 | 999999 |
| Start used in submitted duration | 0 | 100000 |

For a hand check, subtract consecutive event timestamps through the
verified end. Their sum must equal end minus cold invocation start.
Compare the submitted start with the invocation marker independently
of the submitted duration.

### A — accept the synthetic timing condition

`10000 + 90000 + 200000 + 400000 + 150000 + 30000 + 19990 + 1 + 8 = 899999 ms`.

The submitted start matches invocation. Both outputs are verified at
`899999 - 0 = 899999 ms`, one millisecond inside the strict budget.

### B — reject the same-duration claim

The submitted calculation is `999999 - 100000 = 899999 ms`.
Its start coincides with completed acquisition. It omits 10,000 ms of
initialization and 90,000 ms of traversal.

`10000 + 90000 + 300000 + 400000 + 150000 + 30000 + 19990 + 1 + 8 = 999999 ms`.

The cold interval is `999999 - 0 = 999999 ms`, exceeding the limit by
99,999 ms. Reject the submitted start and the cold timing result.
Identical reported durations alone cannot establish equivalent coverage.

### Boundary and missing evidence

Move only A's final verification to `900000 ms`. Reject at equality,
even though both writes were durable at `899990 ms`.

If the invocation marker is missing, the elapsed cold interval is
unknown. If either output lacks successful durable completion or
verification, report readiness is unproven. Do not infer a pass from
the first read, renderer completion, faster output or a partial clock.
Require ordered markers bound to the same invocation. Either output
may finish first.

## Evidence and limits

- The [existing synthetic receipt](../wastephaseclock/fixture.json)
  separates connection setup from invocation. Its start is 1000 ms,
  first read 5000 ms and end 900999 ms. Subtraction gives 899999 ms.
  Its [audit tests](../wastephaseclock/audit.test.js) cover strict
  equality, late output and invocation identity. The intermediate
  timestamps above are handwritten extensions for this review.
- The [acquisition design](../../adapters/ci/wasteacquisitiondesign/README.md)
  places cold setup, traversal, normalization, native rendering and
  durable verification within one stopwatch across the required scopes.
- The [readback fixture](../../services/wastereport/p1clockreadback/README.md)
  demonstrates why stopping at the second write can produce a false
  pass. Its scripted output clock alone cannot establish acquisition time.
- [D14](../../docs/decisions.md#d14--one-public-waste-report-acceptance-run)
  governs separate acceptance work. This review supplies no measured
  cold invocation, independent roster recount, real output correctness
  evidence or product acceptance result.

No provider collection, executable changes or new test framework are
required for this inspection.
