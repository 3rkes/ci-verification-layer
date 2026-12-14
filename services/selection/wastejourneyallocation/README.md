# Standalone contribution ledger

From services/selection, run:

```sh
go test -count=1 -v ./wastejourneyallocation -run '^TestStandaloneContributionLedger$'
```

The fictional selected scope contains an 11-second unrelated execution, its separately identified 5-second verified flaky retry (also unrelated), and a 7-second execution of unknown classification. A literal roster checks each report entry by scope, test and attempt. The expected 23 observed seconds include 16 classified seconds and 7 unassigned seconds. One execution has overlapping labels. Replacing the unknown execution with a foreign identity of the same duration must fail coverage. Reasons use a fixed vocabulary. All durations describe synthetic observations only.
