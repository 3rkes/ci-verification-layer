# Nightly observer proof

Run `go test ./...` from `services/safetynet/nightobserver/`. This standalone Go package uses the repository's merged adapter contract and synthetic data.

Create one Observer per configured workflow, UTC window, decision, inventory and selection. Poll it sequentially. The adapter verifies scheduled workflow identity and start time, which its returned attempts do not expose. The observer verifies repository, revision, runner, run and attempt bindings again on the results and individual events. It expects schema-validated events from the adapter.

Each receipt reports distinct candidate attempts and observed omitted failures and errors across polls. FinalMisses is absent on incomplete evidence. A late candidate can reopen a previously complete window. Receipts and retained evidence live in memory. The fixed-attempt check follows the independent terminal-inventory rule in the merged nightstate fixture (#76). Supply Poll with synthetic terminal records bound to the exact UTC target, decision and run attempt. Each record enumerates every test occurrence, including earlier retries. Exact coverage and terminal delivery can complete a fixed attempt while a second plausible candidate still leaves the window total unknown.

The approved adapter returns completeness flags and event documents. It exposes neither an independent list of executed test attempts nor a window-bound terminal record. The Go fixture supplies those records separately. An adapter-only poll therefore retains observed evidence and leaves the final count unknown. No provider integration or durable storage is exercised.
