# Waste report coverage explanation

Run `npm run show` here to print seven fictional report summaries. Run `npm test`
here to check their user-visible text and contradictory completeness claims.
Both commands use Node 22.6+ with built-in TypeScript stripping.

Observed CI minutes come from an independent measurement of the available
runs. A gap in the run list or duration evidence leaves the whole-window
total unknown, even when the observed subtotal is zero. Missing or unavailable
measurements explain partial coverage even if the input omits the reason.
An empty roster paired with positive measured minutes also leaves the total
unknown. A complete roster
with zero runs and zero measured minutes is the verified-empty control.

From the repository root, run the Platform workflow command:

```sh
.github/scripts/run-area-tests.sh services/wastereport services/ingest dashboard infra db
```
