# Waste export round-trip control

Run from this directory with Go 1.23 and its standard library:

    GOWORK=off GOTOOLCHAIN=local GOPROXY=off go test -v -count=1 ./...

Each synthetic pair consists of an NDJSON input and a manifest with a fixed
SHA-256 digest over its exact bytes, including the final newline. The negative
case truncates a temporary copy after the first intact row. Reload retains
the claimed invocation and window, reports the digest mismatch, and exposes
no rows. A separately reloaded previous pair has its own identity and rows.
This test-only control exercises local fixture integrity.
