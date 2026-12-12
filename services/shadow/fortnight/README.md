# Synthetic fortnight summary

From the repository root run:

    cd services/shadow && go test ./fortnight

The Go test loads the merged launch-summary fixture and checks both hand-counted snapshots. A separate synthetic timing case gives each attempt 30 seconds and expects 1.5 omitted test-minutes across three omitted attempts.

Aggregate accepts normalized decisions and partial or complete receipts for a single repository. Its explicit window spans 336 hours, start inclusive and end exclusive. Receipts through the as-of timestamp qualify. A trusted caller must establish a controlled full-suite run for the exact decision, PR and head and attest every included attempt before setting Verified. Complete additionally attests that the entire run is present. These flags are attestations, never inferred from customer labels. Identical repeat deliveries count once. Conflicting complete deliveries produce an error.

WindowPRs lists distinct eligible PRs. ComparedPRs is the distinct-PR denominator for comparisons with at least one matching complete report. Incomplete lists each outstanding decision, including those on an otherwise compared PR. Misses preserves each omitted failure or error and its run and test attempt identity. MissCountIsLowerBound labels the known miss count whenever a decision lacks a complete comparison or a verified run still has only partial receipts. An empty list with this flag means zero known misses and an unknown final count. Verified partial attempts can establish a miss before their PR qualifies for the denominator. A complete report for the same run must include those attempts consistently. Retransmitted attempts count once. A final count describes the supplied window evidence as of the cutoff. The known-miss list can include PRs outside ComparedPRs, so dividing its length by that denominator would mix populations.

ObservedOmittedMinutes sums supplied durations for omitted attempts. EstimatedWouldSaveMinutes covers comparable reports only, and is absent when any omitted duration is missing or there are no comparisons. It estimates aggregate test execution time, independent of runner parallelism, billing and wall clock time. MeasuredSavedMinutes stays absent. Confidence remains unknown.

The fixture has no durations. Stored event reads, production provenance verification, and rollout are pending upstream integration.
