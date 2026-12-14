# Producer outcome isolation

From the repository root, reproduce the fictional read-only waste report cases offline with Go 1.23:

```sh
cd services/selection
GOPROXY=off go test -count=1 -v ./wastetestfamily -run '^TestProducerOutcomeIsolation$'
```

Each table row pins one producer's report for a displayed test at one revision. Only the first failed attempt's seconds are attributed when a recognized second attempt passes. A foreign outcome leaves only its measured seconds unknown and preserves the independent pass. A producer without matching attempts has no observed duration to assign. These are test-local accounting examples, with no measured savings or production integration.
