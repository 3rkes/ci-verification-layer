# Exact duration on the wire

**Format choice pending cross-area approval.** This offline comparison asks whether two readers can recover the same measured duration and display it to the nanosecond. The existing [renderer at the review base](https://github.com/3rkes/ci-verification-layer/blob/963b64ac7cd5a4301f150ea1ff37e120350ff167/services/wastereport/exactdurationrender/render.go) uses integer seconds. The two candidates below use JSON strings. A bare JSON number can lose precision when a reader parses it as a JavaScript Number.

| Nanosecond string | Decimal-second string | Exact displayed seconds |
|---|---|---|
| `"0"` | `"0.000000000"` | 0.000000000 s |
| `"9007199254740992"` | `"9007199.254740992"` | 9007199.254740992 s |
| `"9007199254740993"` | `"9007199.254740993"` | 9007199.254740993 s |
| `"9223372036854775807"` | `"9223372036.854775807"` | 9223372036.854775807 s |

Nanosecond strings go directly to an exact integer parser. For display, divide by one billion and pad the remainder to nine digits. Decimal-second strings already match the display digits. To recover nanoseconds, split at the point and combine the two parts using exact integers. Both spellings use unsigned ASCII digits and omit leading whole-part zeros except for zero itself. The seconds candidate requires exactly nine fractional digits.

For this comparison the inclusive range is zero through signed 64-bit maximum nanoseconds. Reject negative inputs, bare numbers, exponents, excess fractional digits and either spelling of maximum plus one (`"9223372036854775808"` or `"9223372036.854775808"`). For a subtotal, reject an addend greater than maximum minus the current total before adding. Never clamp, wrap or round. Missing measurement stays unknown. An exact observed subtotal alone cannot establish complete retry attribution or window coverage. [Handoff context #655](https://github.com/3rkes/ci-verification-layer/issues/655) · [Acquisition context #667](https://github.com/3rkes/ci-verification-layer/pull/667)

## Reproduce offline

Run from any directory with Python 3. The literal pairs above supply expectations independently of the integer division. Decimal scaling checks the reverse direction. The binary64 comparison shows the failure a reader can introduce before formatting.

```sh
python3 - <<'PY'
from decimal import Decimal
scale = 10**9
limit = 2**63 - 1
for ns, seconds in [(0, "0.000000000"),
                    (2**53, "9007199.254740992"),
                    (2**53 + 1, "9007199.254740993"),
                    (limit, "9223372036.854775807")]:
    whole, fraction = divmod(ns, scale)
    assert f"{whole}.{fraction:09d}" == seconds
    assert Decimal(seconds) * scale == ns
    print(ns, seconds, "s")
assert float(2**53) == float(2**53 + 1)
assert int("9223372036854775808") == Decimal("9223372036.854775808") * scale > limit
assert 1 > limit - limit  # Adding 1 ns to a maximum subtotal must fail.
PY
```
