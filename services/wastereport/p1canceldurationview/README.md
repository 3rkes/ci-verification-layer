# Canceled work in standalone P1 duration coverage

Use this worksheet to review both native views of a synthetic report. The input is a partial, already assembled report roster with three distinct observed identities. It exercises rendering of supplied rows. Acquisition uses a validated start for window membership, so a queue timestamp alone cannot establish that the never-started identity belongs in a start-filtered cohort.

| Job in synthetic run R, attempt 1 | Outcome | Queued | Started | Ended or closed |
|---|---|---|---|---|
| A | Canceled while running | 09:00:00 | 09:00:57 | 09:01:14 |
| B | Canceled while queued, never started | 09:02:00 | absent | 09:02:41 |
| C | Success | 09:03:00 | 09:03:08 | 09:03:51 |

All clocks are UTC on 2030-01-01. The roster contains no pricing evidence.

## Hand-worked acceptance oracle

Count the three roster identities before inspecting outcome. Across the minute boundary A ran for 3 + 14 = 17 seconds. B has no start from which to subtract. Its 41 seconds in queue supply no execution measurement. C ran for 51 − 8 = 43 seconds. Circle A and C as the two measured identities and sum their intervals once.

| Check in each native view | Accept |
|---|---|
| Cohort and observed row count | partial, 3 |
| Timed among observed rows | 2/3 |
| Observed seconds | 60 |
| Priced among observed rows | 0/3 |
| Full cohort total, full duration, actual billing | unknown in text, null in JSON |

## Negative expectations

Review each proposed reading independently against the ledger, in both formats.

- Reject 43 seconds and 1/3 timed. Filtering on success discards A's 17 seconds.
- Reject 60 seconds and 3/3 timed. Assigning zero to B leaves the sum unchanged but invents a third measurement.
- Reject 101 seconds and 3/3 timed. The extra 41 seconds are queue time.
- Reject 60 seconds and 2/2 timed for this supplied roster. Removing B changes the denominator.
- Reject assigning A's 17 seconds to savings. Its timestamps establish elapsed execution only.

## Reproduce offline

Cross-check the roster arithmetic offline with Python 3. The final two lines show the invented-zero and queue-time negative controls, respectively.

```sh
python3 - <<'PYTHON'
from datetime import time

def second(clock):
    t = time.fromisoformat(clock)
    return 3600 * t.hour + 60 * t.minute + t.second

clocks = [('09:00:57', '09:01:14'), (None, '09:02:41'), ('09:03:08', '09:03:51')]
rows = [second(end) - second(start) if start else None for start, end in clocks]
for candidate in (rows, [rows[0], 0, rows[2]], [rows[0], 41, rows[2]]):
    timed = [value for value in candidate if value is not None]
    print(candidate, sum(timed), f'{len(timed)}/{len(candidate)}')
PYTHON
```

From the repository root with Go 1.23 or later, run the following block. The local renderer accepts previously normalized seconds, so verify the input seconds against the clocks above first. Compare each output directly with every entry in the acceptance table. The shell passes the projection through standard input and creates no report file.

```sh
(
  cd services/wastereport/exactdurationrender || exit 1
  export GOTOOLCHAIN=local GOPROXY=off GOWORK=off
  for view in text json; do
    go run ./cmd/render /dev/stdin "$view" <<'INPUT' || exit 1
{"repo":"synthetic","window":["2030-01-01T00:00:00Z","2030-01-02T00:00:00Z"],"complete":false,"jobs":[
  {"run":"R","attempt":"1","job":"A","seconds":17,"priced":false},
  {"run":"R","attempt":"1","job":"B","seconds":null,"priced":false},
  {"run":"R","attempt":"1","job":"C","seconds":43,"priced":false}]}
INPUT
  done
)
```

For the zero-duration negative control, repeat with B's null changed to 0. In each view the subtotal should still read 60 and timed coverage should change to 3/3, which fails the original ledger. This worksheet uses invented clocks and supplies no provider measurement.
