# Receipt cutoff reconciliation

Run the fictional example from `services/selection` with:

```sh
go test -count=1 -v ./wasteevidenceasof -run '^TestReceiptCutoff$'
```

The receipt clock uses integer ticks. A capture includes receipts received at or before its cutoff. The late classification describes an event at tick 4 but arrives at tick 20. Recomputing tick 10 with the full ledger still leaves that observation unknown.

Both captures report the same five observed keys and their independently recorded durations (39 seconds total). At tick 20 the revised key has an explicit replacement of its current receipt. A missing or wrong predecessor and conflicting simultaneous labels each leave the affected key unknown. Reversing presentation order yields the same rows. The example exercises test-local attribution only.
