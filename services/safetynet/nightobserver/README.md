# Nightly observer proof

Run `go test ./...` from `services/safetynet/nightobserver/`. This standalone Go package uses the repository's merged adapter contract and synthetic data.

Create one Observer per configured workflow, UTC window, decision, inventory and selection. Poll it sequentially. The adapter verifies scheduled workflow identity and start time, which its returned attempts do not expose. The observer verifies repository, revision, runner, run and attempt bindings again on the results and individual events. It expects schema-validated events from the adapter.

Each receipt reports distinct candidate attempts and observed omitted failures and errors across polls. FinalMisses is absent on incomplete evidence. A late candidate can reopen a previously complete window. Receipts and retained evidence live in memory. Durable state composition with #76 awaits review and merge.
