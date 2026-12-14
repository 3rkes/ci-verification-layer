# Partial pricing for observed job time

This offline worksheet renders only the listed synthetic rows. In the mixed case the 45-second and 30-second jobs contribute 75 timed seconds (1.25 minutes). The measured zero counts as a third timed observation. The fourth job has a rate but lacks a duration. Only the 45-second job and the measured zero support a model estimate: (45 + 0) × 8 / 60 = 6 synthetic USD cents. The unknown duration and missing rate leave the cost of the entire group unknown. Actual billing, savings, full-window totals and report generation time are unknown in every case.

The hand-calculated rows in `expected.csv` serve as an independent oracle. Removing every rate must preserve 75 observed seconds and yield unknown modeled cost. A zero-cent estimate in that row fails the control. Isolating the untimed row leaves zero timed rows and unknown seconds even though its rate is present. Isolating the measured zero yields one priced timed row and exactly zero modeled cents. Per-job whole-minute rounding would turn the mixed subtotal into two minutes and fail the control.

From the repository root, reproduce with Python's standard SQLite binding. Each invocation uses a fresh in-memory database. The command prints the rendered rows and exits with a unified diff on any mismatch.

```sh
cd services/wastereport/p1partialpricecontrols
python3 - <<'PY'
import difflib
import sqlite3
from pathlib import Path

cursor = sqlite3.connect(":memory:").execute(Path("control.sql").read_text())
lines = [",".join(column[0] for column in cursor.description)]
for row in cursor:
    lines.append(",".join("unknown" if v is None else str(v) for v in row))
actual = "\n".join(lines) + "\n"
print(actual, end="")
expected = Path("expected.csv").read_text()
if actual != expected:
    raise SystemExit("".join(difflib.unified_diff(
        expected.splitlines(True), actual.splitlines(True), "expected", "rendered")))
PY
```

The [exact-duration fixture](https://github.com/3rkes/ci-verification-layer/blob/963b64ac7cd5a4301f150ea1ff37e120350ff167/services/wastereport/exactdurationrender/README.md) supplies the observed-row coverage convention. The [self-serve output model](https://github.com/3rkes/ci-verification-layer/blob/963b64ac7cd5a4301f150ea1ff37e120350ff167/services/wastereport/selfserveoutput/main.go#L87-L112) distinguishes a measured zero estimate from absent pricing evidence. This worksheet supplies its own quantities and rates. It exercises neither renderer nor acquisition and supplies no D14 or production evidence.

### Run the four fixture tests

From the repository root run the owning Platform dispatcher:

```sh
.github/scripts/run-area-tests.sh services/wastereport/p1partialpricecontrols
```

The component manifest invokes Python's standard-library unittest and SQLite.
Each named test checks its complete SQL row against the corresponding CSV row.
The suite also checks the column names and requires exactly one row per case.
