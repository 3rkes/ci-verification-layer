# Synthetic rational-minute control

The accounting producer in `../selfserveaccount/main.go` sums elapsed microseconds as rational minutes and emits Go RatString values (an integer or a fraction). This isolated check uses microseconds as the arithmetic unit. A minute contains 60,000,000 source ticks. Reject a zero denominator before division and any nonzero remainder before returning the quotient.

The independent synthetic subtotal in `../selfserveaccount/README.md` is 120 + 300 + 90 + 60 seconds, or 570,000,000 microseconds. Its accounting value is 19/2 minutes. One tick is 1/60,000,000 minute. Half a tick lies strictly between zero and one, so either integer would change the measurement. Measured zero gives zero ticks. A zero denominator defines no duration, even with a zero numerator.

From the repository root, run the owning dispatcher offline with Node and npm installed:

```sh
npm_config_offline=true npm_config_audit=false npm_config_fund=false bash .github/scripts/run-area-tests.sh services/wastereport/p1rationaldurationcontrol
```

Expect five named synthetic passes and zero skipped. This control exercises arithmetic only. The proposed handoff in `docs/waste-evidence-handoff-proposal.md` leaves the wire choice open.
