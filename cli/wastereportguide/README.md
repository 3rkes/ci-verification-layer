# Offline waste-report exercise

Team engineering use. From the repository root, paste the block below into Bash with Python 3.8+ available. It reads the integration team's workflow twice and keeps both synthetic histories in memory. The sample covers April 1–30, 2026. Removing April 30 simulates a missing day. April 1 remains an observed zero in both controls.

Setup measures the workflow fingerprint and construction of the expected date window. Simulated acquisition measures generation of the two inputs. Each output timer covers aggregation through the flushed report line. Timings use a monotonic clock and exclude interpreter startup.

```bash
python3 -I - <<'PY'
from datetime import date, timedelta
from hashlib import sha256
from pathlib import Path
from time import perf_counter_ns

def elapsed(start):
    return (perf_counter_ns() - start) / 1_000_000

def require(condition, message):
    if not condition:
        raise SystemExit(message)

start = perf_counter_ns()
workflow = Path(".github/workflows/ci-integration.yml")
before = sha256(workflow.read_bytes()).hexdigest()
days = tuple(date(2026, 4, 1) + timedelta(days=i) for i in range(30))
print(f"synthetic setup_ms={elapsed(start):.3f} workflow_before={before}")

start = perf_counter_ns()
# One observed run per date. Every fifth day records zero CI minutes.
complete = {day: (0 if i % 5 == 0 else 10) for i, day in enumerate(days)}
incomplete = complete.copy()
del incomplete[days[-1]]
print(f"synthetic acquisition_ms={elapsed(start):.3f} rows={len(complete)},{len(incomplete)}")

def report(rows):
    missing = [day for day in days if day not in rows]
    observed = sum(rows[day] for day in days if day in rows)
    total = "unknown" if missing else str(observed)
    return len(days) - len(missing), observed, total

for label, rows, expected in (
    ("complete", complete, (30, 240, "240")),
    ("incomplete", incomplete, (29, 230, "unknown")),
):
    start = perf_counter_ns()
    result = report(rows)
    covered, observed, total = result
    print(f"synthetic {label} days={covered}/30 observed_minutes={observed} "
          f"window_minutes={total} first_day_minutes={rows[days[0]]}", flush=True)
    duration = elapsed(start)
    require(result == expected and rows[days[0]] == 0, f"{label} control failed")
    print(f"synthetic {label} output_ms={duration:.3f}")

after = sha256(workflow.read_bytes()).hexdigest()
require(before == after, "owned CI workflow changed during exercise")
print(f"synthetic workflow_after={after} controls=pass")
PY
```

## Recorded local run

The exact block exited 0. The complete control covered 30/30 days and reported 240 observed and window minutes. The incomplete control covered 29/30 days and reported 230 observed minutes with an unknown window total. Both reported zero for April 1. Setup took 0.228 ms, simulated acquisition 0.010 ms, and output 0.068 ms (complete) and 0.010 ms (incomplete). These are single-run synthetic timings.

Before and after SHA-256 for the owned workflow was `90aa15f18972dc35bb25ae10c83ab80112d288aaf7299c6592d89a05100117b1`. The run used the exact pinned base `967065433d320730ae1d9904b14d894bfbefae89`. The tracked workflow directory had no changes before or after the run.

Hosted coverage is documentation-only. The executable example lives in this README and was exercised locally. Real acquisition time, report correctness on external history, and end-to-end readiness remain unverified. The sample's dates, minute counts and printed fields are local test choices. Future data formats and interfaces remain open.
