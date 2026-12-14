# Synthetic observed retry subtotal control (#748)

All evidence in this design exercise is synthetic. Each JSON line describes one partial traversal. Each row is a distinct measured job, represented by integer milliseconds and its attempt attribution. JSON null in a row means the attempt is unresolved. The candidate describes only the observed jobs. The fixture uses local field names.

## Independent expected results

| Case | Evidence arithmetic | Expected decision |
| --- | --- | --- |
| equal | Both jobs are retries. Their 375 + 625 ms account for all 1000 observed ms. | Accept exact 1000 ms and lower bound 1000 ms. |
| over | The same two jobs account for 1000 ms. The proposed 1001 ms includes one millisecond absent from the ledger. | Reject. |
| unknown | The confirmed retry contributes 375 ms. The first attempt contributes zero retry ms. Assigning the remaining job first or retry gives possible subtotals of 375 or 875 ms. | Accept a present null exact value and a measured lower bound of 375 ms. |

Each case starts with partial capture. The maximum and minimum above concern only the measured jobs. Full-window duration and retry totals remain unknown even when the observed exact retry subtotal equals the observed duration.

## Reproduce offline

Run from the repository root with Python 3. The calculation reads only the synthetic file and prints one decision per candidate. The independent expected output follows the command.

```sh
python3 - <<'PY'
import json
from pathlib import Path

fixtures = Path("services/wastereport/p1retrysumcontrol/synthetic.jsonl")
for line in fixtures.read_text().splitlines():
    case = json.loads(line)
    rows = case["rows"]
    for ms, attempt in rows:
        if type(ms) is not int or ms < 0 or attempt not in ("first", "retry", None):
            raise ValueError("invalid synthetic measurement")
    observed = sum(ms for ms, _ in rows)
    lower = sum(ms for ms, attempt in rows if attempt == "retry")
    unresolved = sum(ms for ms, attempt in rows if attempt is None)
    expected = dict(observed_ms=observed, retry_lower_ms=lower,
                    exact_retry_ms=None if unresolved else lower, capture="partial")
    candidate = case["candidate"]
    valid = candidate.keys() == expected.keys() and all(
        type(candidate[k]) is type(v) and candidate[k] == v for k, v in expected.items()
    )
    print(case["case"], "accept" if valid else "reject")
PY
```

```text
equal accept
over reject
unknown accept
```
