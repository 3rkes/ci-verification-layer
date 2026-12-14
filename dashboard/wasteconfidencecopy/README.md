# Standalone 30-day report evidence examples

The synthetic fixtures in `confidence.test.js` use one entry per observed job.
A number is its measured duration in minutes. A null entry has no duration.
`durationsRun` records whether the duration measurement ran. Membership
describes the roster for the whole window independently of duration coverage.
The fixture fields are local to these examples.

From the repository root, run the existing [platform job](https://github.com/3rkes/ci-verification-layer/blob/967065433d320730ae1d9904b14d894bfbefae89/.github/workflows/ci-platform.yml)
discovery script for this component offline:

```sh
npm_config_offline=true npm_config_audit=false npm_config_fund=false .github/scripts/run-area-tests.sh dashboard/wasteconfidencecopy
```

The `dashboard/wasteconfidencecopy/package.json` Platform group runs these named cases.
Each compares the entire rendered text with its checked-in snapshot.

- [exhaustive roster with missing duration](snapshots/missing-duration.txt)
- [partial retention has no roster denominator](snapshots/partial-retention.txt)
- [verified empty window has no activity](snapshots/verified-empty.txt)
- [measured zero for an observed job](snapshots/measured-zero.txt)
- [duration measurements not run](snapshots/not-run.txt)
