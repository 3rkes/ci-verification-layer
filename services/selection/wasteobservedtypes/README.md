# Observed and estimated test time

This offline Go test accepts measured receipts and independent estimates through separate typed inputs. Membership in the observed map records which exact suite and test keys have measured time. All records belong to the fictional suite `fictional-suite`.

| Case | Measured inputs | Independent estimate | Expected observed times | Expected estimated time |
| --- | --- | --- | --- | --- |
| Both sources | TestAmber 7s, TestCobalt 11s | TestAmber 7s | TestAmber 7s, TestCobalt 11s (18s total) | TestAmber 7s |
| Estimate substitution | TestCobalt 11s | TestAmber 7s | TestCobalt 11s only (11s total) | TestAmber 7s |

Removing the TestAmber receipt leaves its key absent from observed coverage even though its estimate matches the receipt exactly. TestCobalt retains its independent measurement in both cases.

From the repository root, run:

```sh
cd services/selection
go test -count=1 -v -run '^TestObservedAndEstimatedTime$' ./wasteobservedtypes
go list ./... | grep '/wasteobservedtypes$'
go vet ./...
go test -race ./...
```

The focused command should report PASS for both named cases. The final two commands reproduce the Go step of the hosted Selection workflow.
