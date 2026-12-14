# Offline benchmark attestation

From the repository root:

```sh
cd cli/wasterunattestation
node attest.cjs fictional-run fictional-scope capture.json event.json
npm test
```

The first two arguments are the caller's expected invocation and scope. Supply two separate local JSON files in capture, elapsed-event order. Both receipts must declare the matching role, invocation, scope and current flag. A pass also requires an explicitly accepted capture and the synthetic-complete timer marker. Failure exits 1. Stdout contains one JSON line with verdict and elapsedEvent.

The timer records a fictional completion marker. An unknown or absent timer emits exactly `{"verdict":"fail","elapsedEvent":"unmeasured"}` followed by a newline and exits 1. The fixture trusts the caller and synthetic receipt contents. It provides no cryptographic provenance, wall-clock measurement, provider comparison or production integration.
