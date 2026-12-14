# Waste report capture attestation lag

These synthetic completed invocations contain the same two captured job attempts.
The first independent roster is partial, so the captured subtotal cannot establish
the full observed amount. The second roster is confirmed complete and its attempt
identities match the capture exactly. Runner-seconds describe fixture durations.

From this directory, reproduce both reports and run the named controls offline
with Go 1.23 and the standard library:

```sh
export GOWORK=off GOTOOLCHAIN=local GOPROXY=off
go run . -format markdown
go run . -format json
go test -count=1 -v ./...
```
