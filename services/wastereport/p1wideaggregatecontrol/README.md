# Synthetic P1 wide aggregate worksheet

Use one synthetic invocation and nonnegative whole-unit addends already accepted
within signed 64-bit range. For this worksheet only, choose an inclusive aggregate
maximum M = 2^64 − 1. The choice makes every starting subtotal reachable with
two rows. The shared representation and production limit remain open.

Let A = 9223372036854775807 = 2^63 − 1. Starting at zero, add the
rows left to right. Before adding x to subtotal s, refuse if x > M − s.
Refusal yields no aggregate for that sequence.

| Synthetic rows | Independent expected outcome |
| --- | --- |
| A, 1, 1 | 9223372036854775809 (2^63 + 1) |
| A, A, 1 | 18446744073709551615 (2A equals M − 1) |
| A, A, 1, 1 | refuse (mathematical sum equals 2^64) |

Reproduce offline with Python 3 from any directory. Compare stdout line by
line with the table. The odd first result also detects loss to binary64 rounding.

```sh
python3 - <<'PY'
a = (1 << 63) - 1
maximum = (1 << 64) - 1
for rows in [(a, 1, 1), (a, a, 1), (a, a, 1, 1)]:
    subtotal = 0
    for row in rows:
        if row > maximum - subtotal:
            print("refuse")
            break
        subtotal += row
    else:
        print(subtotal)
PY
```

Scope and retry attribution remain separate evidence under #655. This arithmetic
worksheet supplies neither and makes no D14 timing or acceptance claim.
