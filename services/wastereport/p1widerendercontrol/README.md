# P1 wide-duration control (#744)

All inputs, views and evidence here are synthetic. This design exercises the
observed-duration field in isolation. The [handoff proposal](../../../docs/waste-evidence-handoff-proposal.md)
leaves the wire open. The JSON labels below belong to this worksheet only.
[D14](../../../docs/decisions.md#d14--one-public-waste-report-acceptance-run)
concerns a separately gated acquisition.

## Inputs and independent expectations

Start with one measured first attempt lasting 9,223,372,036 whole seconds
plus 999,999,999 ns. For B add a distinct measured first attempt lasting 1 ns.
Both subtotals exceed 2^53 ns and signed 64-bit maximum. Adding the 1 ns job
to the existing 999,999,999 ns fraction gives 1,000,000,000 ns. The fraction
returns to zero and the whole-second field increases by one. Under partial traversal these
values describe only the observed subtotal.

| Case | Expected human-readable duration | Expected JSON value, integer-ns candidate | Expected JSON value, fixed-nine decimal-seconds candidate |
| --- | --- | --- | --- |
| A | 9223372036.999999999 s | `"9223372036999999999"` | `"9223372036.999999999"` |
| B | 9223372037.000000000 s | `"9223372037000000000"` | `"9223372037.000000000"` |

For text, derive the whole and fractional parts by carrying one billion ns.
For the integer JSON oracle, work backwards from B: 9,223,372,037 billion
ns minus one ns gives A. For the decimal JSON oracle, subtract one unit
in the ninth decimal place from B. Check each native view against its own
literal, including text units and JSON string type. Agreement between views
cannot detect a shared loss of precision. If a future contract caps the
range at signed 64-bit, both rows instead require explicit rejection before
output. The wide expectations apply only to a profile supporting these sums.

## Reproduce the worksheet offline

From any directory, run this block with Python 3 and its standard library.
It prints synthetic observations for manual comparison with the two table
rows. The decimal path forms a subtotal in seconds from the job inputs
independently of the integer path.

```sh
python3 -I - <<'PY'
from decimal import Decimal
import json

for case, extra_job_ns in [('A', 0), ('B', 1)]:
    ns = 9223372036 * 10**9 + 999999999 + extra_job_ns
    whole, fraction = divmod(ns, 10**9)
    seconds = Decimal('9223372036.999999999') + Decimal(extra_job_ns).scaleb(-9)
    print(case, f'{whole}.{fraction:09d} s', json.dumps(str(ns)),
          json.dumps(format(seconds, '.9f')))

# Deliberately corrupt just the JSON path for A via binary64.
bad = json.dumps(str(int(float(9223372036999999999))))
print('A corrupted JSON:', bad)
PY
```

The corrupted A prints `"9223372036999999488"`. Its human-readable view
still passes, but its JSON must fail A's integer-ns oracle: it is 511 ns below the correct
subtotal. Conversely, substituting B's text in A with A's JSON intact must
fail the text oracle. These are worksheet observations only.
