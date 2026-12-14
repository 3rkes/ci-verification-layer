# Synthetic rational-minute control

The accounting producer in `../selfserveaccount/main.go` sums elapsed microseconds as rational minutes and emits Go RatString values (an integer or a fraction). Each minute contains 60,000,000 source ticks. Reject a zero denominator before division. Require a zero remainder at microsecond precision, then multiply the whole-microsecond quotient by 1,000 to obtain integer nanoseconds. All arithmetic uses BigInt.

The independent synthetic subtotal in `../selfserveaccount/README.md` is 120 + 300 + 90 + 60 seconds. At one billion nanoseconds per second, its accounting value of 19/2 minutes must yield 570,000,000,000 ns. A single source tick (1/60,000,000 minute) gives 1,000 ns. Half a tick would be 500 ns and must be rejected because the source measures whole microseconds. Measured zero gives exactly 0 ns. A zero denominator defines no duration, even with a zero numerator.

From the repository root, run the owning dispatcher offline with Node and npm installed:

```sh
npm_config_offline=true npm_config_audit=false npm_config_fund=false bash .github/scripts/run-area-tests.sh services/wastereport/p1rationaldurationcontrol
```

Expect five named synthetic passes and zero skipped. This control exercises arithmetic only. The proposed handoff in `docs/waste-evidence-handoff-proposal.md` leaves the wire choice open.
