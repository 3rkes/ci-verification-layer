# UTC job-start window oracle

The synthetic ledger covers November 2026 UTC, from November 1 inclusive to December 1 exclusive. The input supplies one job per run attempt and a valid finish for each job. Membership follows the job start. Included executions contribute their full elapsed time.

| Run/attempt | Hand decision | Contribution |
| --- | --- | --- |
| 11/1 | Starts one minute before November and ends in November | Excluded |
| 12/1 | Starts exactly at the lower bound | 00:03 minus 00:00 = 180 seconds |
| 11/2 | November retry of the October workflow | 08:04 minus 08:00 = 240 seconds |
| 13/1 | Starts at 23:59 and finishes at 00:01 the next day | 60 + 60 = 120 seconds |
| 14/1 | Starts exactly at the upper bound | Excluded |
| 15/1 | Start missing, with workflow creation before November and finish during November | Unknown membership and duration |

**Measured:** the complete five-row control totals 180 + 240 + 120 = 540 job-seconds (9 job-minutes). Adding 15/1 preserves that measured subtotal. **Unknown:** the six-row window total and member count are incomplete. **Estimated:** this fixture computes no estimates. It exercises a local specification with whole-second UTC timestamps, independent of the report service. It makes no inference about provider inventory, billed minutes, costs or savings.

From the repository root, run the two named tests offline:

```sh
node --test replay/wastewindoworacle/window.test.mjs
npm_config_offline=true npm_config_audit=false npm_config_fund=false bash .github/scripts/run-area-tests.sh replay
```

The hosted `shadow` job invokes the same area runner for `services/shadow services/safetynet replay`. The replay package discovers the tests named “UTC job starts include the lower bound, crossing job and older workflow retry” and “missing job start preserves measured subtotal and makes the window total unknown”. The PR check log supplies the execution receipt for its tested revision.
