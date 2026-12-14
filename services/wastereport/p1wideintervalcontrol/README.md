# Synthetic P1 wide-interval control (#740)

Design-only acceptance example for the [P1 handoff proposal](../../../docs/waste-evidence-handoff-proposal.md). All endpoints and results are synthetic. The comparison uses elapsed nanoseconds internally and leaves the report wire choice open.

Measure from `2000-01-01T00:00:00.000000000Z` to `2400-01-01T00:00:00.000000001Z`. In the 400 complete Gregorian years 2000 through 2399, 100 years are divisible by four. Omit 2100, 2200 and 2300, and retain 2000. This gives 400 × 365 + 97 = 146,097 days. At 86,400 seconds per day, that is 12,622,780,800 seconds, plus the endpoint difference of one nanosecond. The independent expected elapsed value is **12,622,780,800,000,000,001 ns**.

Reproduce offline using Python 3 and its standard library. Calendar subtraction below provides a separate calculation from the hand count. The negative control models an implementation that saturates the elapsed nanoseconds before any subsequent widening or unit conversion.

```sh
python3 - <<'PY'
from datetime import date

start = "2000-01-01T00:00:00.000000000Z"
end = "2400-01-01T00:00:00.000000001Z"

def midnight_ns(endpoint):
    day, fraction = endpoint.split("T00:00:00.")
    return date.fromisoformat(day).toordinal() * 86400 * 10**9 + int(fraction[:-1])

expected = 12622780800000000001
elapsed = midnight_ns(end) - midnight_ns(start)
saturated = min(elapsed, 2**63 - 1)
assert elapsed == expected
assert saturated == 9223372036854775807 and saturated != expected
print(elapsed, saturated)
PY
```

Expected synthetic output is `12622780800000000001 9223372036854775807`. The second value fails the same equality oracle even if subsequently stored in an arbitrary-precision integer.
