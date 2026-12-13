# Chronological cohort fixture

Run from the repository root with Python 3.10 or later:

```sh
python3 -B -m unittest discover -s services/model/cohortfixture -v
```

The tests construct synthetic observations in memory. Each repository and tested
revision gets one assignment across all runs, attempts and outcomes. The
fixture accepts whole-second UTC timestamps in YYYY-MM-DDTHH:MM:SSZ form.
Completion, publication and receipt must occur in that order (ties allowed).

Training covers January 2026 UTC, calibration February, and evaluation March.
Each month includes its first instant and excludes the next month's first
instant. All three timestamps on every observation must fall in the same
window. Missing, ambiguous, out-of-range or out-of-order evidence holds the
whole revision. A passing retry or delayed publication across a boundary also
holds the earlier observations with it.

The command exercises synthetic partition assignments only. It uses the Python
standard library and requires no installation or network. The manifest-based
selection area runner does not discover this standalone fixture. Evidence is
limited to these cases, with no model training, recorded replay, measured
savings, production policy or live activation.
