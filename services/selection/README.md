# Selection core

`Select` uses a per-repo, per-runner snapshot: a complete test inventory,
direct coverage (file to test IDs), and a resolved static import graph
(importer file to imported files). Use canonical slash-separated paths under
the repository root and the runner's exact test IDs. A graph with no edges is
an explicit empty map; a missing snapshot is an input error. The core reads no
repository files and executes no code. Import resolution is upstream.

The core includes tests covering changed files and their transitive importers.
Tests absent from the coverage snapshot always run. Every skipped test records
its ID and the exclusion rule. A changed file with no direct test coverage is
reported even when it appears in the graph; the package returns a full-suite
decision with no skips. On any input error, callers must run the full suite,
not use the empty result or attempt to salvage a partial selection. A caller
must also fall back when it cannot establish that the snapshots match the
runner and revision. A valid snapshot is not proof of complete runtime
coverage (for instance, it may miss dynamic loading); this core does not
replace shadow mode or the separate safety rules.

Run the offline checks with `go vet ./... && go test -race ./...` from this
directory. Fixtures model resolved edges and test IDs for Go, Python and
mixed TypeScript/JavaScript, plus simulated PR outcomes. Reported replay
seconds are sums of fixture test durations, not wall time or billed CI minutes.
They are not evidence from real PR history or a release claim.
