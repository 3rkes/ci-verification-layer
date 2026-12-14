# P1 wide-digit acceptance design

All inputs, expected results and traces below are synthetic. This design examines the integer-nanosecond candidate in the [pinned wire comparison](https://github.com/3rkes/ci-verification-layer/blob/ae95370e416055e35c69852d44fd6b5e828a19a9/services/wastereport/p1wirecompare/README.md). Its local inclusive ceiling is 2^63 − 1 nanoseconds. The shared wire choice remains open.

For a decoded field, require a string. Check its length before scanning its characters or calling an integer converter. Reject lengths outside 1–19. Accept only ASCII characters U+0030 through U+0039, with a leading zero permitted only for the single character zero. At width 19, compare lexicographically with the decimal ceiling before conversion. Equal-width ASCII digits sort in numeric order. Convert an accepted value exactly once with an exact base-ten integer converter. Emit only a fixed status and conversion count in the review trace. Keep input, parsed values and exception text out of diagnostics.

## Independent expected results

The first two rows follow from doubling 2^62 = 4611686018427387904 and subtracting one for the inclusive maximum. Both resulting decimal spellings have 19 digits. The next two rows exceed the width by construction. A late invalid character in the fourth row distinguishes the length-first rule from a grammar-first scan.

| Synthetic specimen | Expected status | Conversion calls |
|---|---|---:|
| Decimal maximum, ending in 807 | accept | 1 |
| Decimal maximum plus one, ending in 808 | range | 0 |
| Twenty ASCII ones | length | 0 |
| 4095 ASCII ones followed by a letter | length | 0 |
| Single ASCII zero | accept | 1 |
| Two zeros, signed one, padded one, exponent, Arabic-Indic digit, or trailing newline | syntax (each) | 0 |
| Empty string | length | 0 |
| Numeric zero supplied as a number | type | 0 |

## Offline review

Run this worked example from any directory using Python 3. Read the lines in table order. The six syntax specimens each produce one line. The local counter marks entry to conversion, including any failed attempt. For a negative control, repeat with the equal-width ceiling comparison changed from `>` to `>=`. The maximum then produces `range 0`, contradicting the first row.

```sh
python3 -I - <<'PY'
def trace(field):
    calls = 0
    if type(field) is not str:
        return "type", calls
    if not 1 <= len(field) <= 19:
        return "length", calls
    if (len(field) > 1 and field[0] == "0") or any(
        not "0" <= ch <= "9" for ch in field
    ):
        return "syntax", calls
    if len(field) == 19 and field > "9223372036854775807":
        return "range", calls
    calls += 1
    int(field, 10)
    return "accept", calls

for specimen in (
    str(2**63 - 1), str(2**63), "1" * 20, "1" * 4095 + "X", "0",
    "00", "+1", " 1", "1e0", "\u0661", "1\n", "", 0,
):
    print(*trace(specimen))
PY
```
