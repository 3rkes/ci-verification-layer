# Unresolved generated inputs

From the repository root, run the fictional acceptance cases offline:

```sh
cd services/selection
go test -count=1 -v ./wastedependencyunknown -run '^TestGeneratedInputImpact$'
```

The three measured executions total 19 synthetic seconds. Missing lineage leaves 9 seconds unknown with the fixed reason `unresolved generated input`. A complete single-input generator record at the tested revision connects 6 seconds to the changed input. An independent complete record connects 4 seconds to a different input. Both stale-revision controls preserve the same result. All inputs and classification code live in the test package.
