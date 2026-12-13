# Synthetic waste report artifact

Run from this directory with Go 1.23 and the standard library.

    GOWORK=off GOTOOLCHAIN=local GOPROXY=off go test -count=1 -v ./...

This test-only reader accepts version 1 of a local fake JSON envelope. The
positive example yields 3 waste minutes out of 10 total per workflow run. A
verified empty example with two explicit zeros yields 0 out of 0. Neither
example computes a percentage. An unknown evidence state, absent amount or
inconsistent denominator yields an error and no row.

The platform workflow discovers this directory through its go.mod. Production
acceptance requires separate evidence for at least 30 days of history and
delivery in under 15 minutes. These examples exercise artifact format only.
