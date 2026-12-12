# Offline synthetic savings audit

From this directory, with Go 1.23 or later:

    go test ./...
    go run . demo/a < testdata/synthetic.json

Supply one exhaustive fixture and an exact repository ID. Standard output contains one JSON report on success. An unavailable comparison fails the whole requested export with a nonzero exit, a reason on standard error, and no amounts.

Each decision names its synthetic inclusion reason and the exhaustive source IDs for one full baseline run and one candidate run. The decision also records independent positive expected attempt counts for both runs. Supply those counts from the synthetic run manifest independently of the available event IDs. A missing final retry invalidates the comparison even if its ID and event are both absent. The fixture author assigns a comparison key for the same revision, workload, runner and accounting basis. Each event represents the complete runner-milliseconds for one run attempt. Repeated deliveries of identical evidence collapse. Distinct attempts count once each on their own side; numbering starts at one. All scoped events must be consumed exactly once. Source identity is scoped to the repository. Conflicting identities are refused within the supplied snapshot. Completeness beyond that snapshot requires external evidence.

Measured rows compare synthetic observed full and selected runs. Estimated rows use a modeled candidate. The baseline is the denominator. Savings are signed baseline minus candidate, expressed in integer milliseconds; divide by 60,000 for minutes. Each amount can be reconstructed from the source events embedded in that row. There is no cross-provenance total.

This fixture-only command exercises the accounting semantics from #75 independently. Stored-event reconciliation and operational acceptance for #28 depend on #26 and #20.
