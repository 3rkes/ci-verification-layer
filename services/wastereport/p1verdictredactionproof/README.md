# P1 verdict redaction worksheet

The internal report and the separate candidate artifact contain invented data. The
42 seconds are a fixture value. This exercise produces no measured provider evidence.

For this worksheet a candidate object must contain exactly `verdict` and
`elapsed_seconds`. The verdict must be the exact string `pass` or `fail`.
Elapsed seconds must be a finite, nonnegative JSON number. Acceptance here means
the candidate passes the redaction check, including when its P1 verdict is `fail`.

## Expected observations

Each row starts with the clean candidate. A replacement changes only the named
value. An addition copies one field from the internal report.

| Case | Change | Expected observation |
| --- | --- | --- |
| clean | None | accept |
| fail | Replace verdict with `fail` | accept |
| repository | Add repository | refuse fields |
| date | Add date | refuse fields |
| receipt | Add receipt | refuse fields |
| row_id | Add row ID | refuse fields |
| verdict-content | Append repository to verdict | refuse verdict |
| timing-content | Append receipt to seconds as text | refuse seconds |
| boolean-time | Replace seconds with true | refuse seconds |
| missing-time | Remove seconds | refuse fields |

## Reproduce offline

From the patched repository root, run this block with Python 3. Compare its
printed observations with the final column above. It reads only the two local fixtures.

```sh
cd services/wastereport/p1verdictredactionproof
python3 - <<'PY'
import json
import math
from pathlib import Path

internal = json.loads(Path("internal.json").read_text())
clean = json.loads(Path("candidate.json").read_text())

def review(candidate):
    if type(candidate) is not dict or set(candidate) != {"verdict", "elapsed_seconds"}:
        return "refuse fields"
    if candidate["verdict"] not in ("pass", "fail"):
        return "refuse verdict"
    seconds = candidate["elapsed_seconds"]
    if type(seconds) not in (int, float) or seconds < 0:
        return "refuse seconds"
    if type(seconds) is float and not math.isfinite(seconds):
        return "refuse seconds"
    return "accept"

def observe(case, candidate):
    print(case, review(candidate), sep=" | ")

observe("clean", clean)
observe("fail", dict(clean, verdict="fail"))
for key in ("repository", "date", "receipt", "row_id"):
    observe(key, {**clean, key: internal[key]})
observe("verdict-content", dict(clean, verdict=clean["verdict"] + " " + internal["repository"]))
observe("timing-content", dict(clean, elapsed_seconds=str(clean["elapsed_seconds"]) + " " + internal["receipt"]))
observe("boolean-time", dict(clean, elapsed_seconds=True))
observe("missing-time", {"verdict": clean["verdict"]})
PY
```
