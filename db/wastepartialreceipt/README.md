# Partial receipt acceptance fixture

This test-only package writes synthetic snapshots to temporary JSON files and
loads them into fresh values. Each snapshot stores the expected scope, observed
run count and runner-seconds independently of the receipts. Repeated receipts
describe the same snapshot. Certification requires agreement on the scope and
coverage, including an explicit complete receipt for an empty window.

With Go 1.23, reproduce offline from this directory:

    GOWORK=off GOTOOLCHAIN=local GOPROXY=off go test -v -race -count=1 ./...

To reproduce the Platform job from the repository root:

    .github/scripts/run-area-tests.sh services/wastereport services/ingest dashboard infra db
