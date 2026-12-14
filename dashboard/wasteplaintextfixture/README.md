# Plain text waste report review

From this directory on Node 22.6 or later, reproduce each simulated report
and compare its stdout with the reviewed snapshot. The local test runs all three
comparisons and checks that an unknown fixture exits 2 with empty stdout.

```sh
node --experimental-strip-types report.ts partial
node --experimental-strip-types report.ts partial-zero
node --experimental-strip-types report.ts verified-zero
npm test
```

## Review checklist

- [ ] Read each snapshot top to bottom in a text terminal. Each line pairs a
  label with its value. Status, units and evidence classes are spelled out.
- [ ] In the partial case, November 2 has no observation. Each observed subtotal
  carries its affected denominator (2/3 days). The two observed
  days contain 20 CI minutes, 5 unrelated minutes and 2 flaky retry minutes.
  One of two observed changes has a recorded agent signal.
- [ ] In the partial-zero case, two observed days have zero minutes and one
  observation is missing. Confirm the status reads "Incomplete history" and each
  subtotal retains its 2/3-day denominator.
- [ ] In the verified-zero case, all three daily records explicitly contain
  zeros. Read zero minutes, no recorded flaky tests and an inapplicable share
  with its reason. Check the distinction from the missing day above.
- [ ] Read the same labels in monochrome or aloud. No color, icon, table
  alignment, browser or hover interaction is needed to recover meaning.

## Evidence boundary

The three-day inputs in `cases.json` are synthetic daily aggregates.
The snapshots cover presentation and arithmetic for those inputs only.
Real-history coverage and connection-to-report latency remain unmeasured.
