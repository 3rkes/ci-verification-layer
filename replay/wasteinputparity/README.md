# Synthetic waste input parity

From the repository root, run the hosted-discovered replay suite locally with
`npm --prefix replay test`. Print the three bounded verdicts with
`node replay/wasteinputparity/report.js`: match, match, roster-mismatch.

The handwritten ledger expects four identities, two timed, two untimed and
30 observed synthetic seconds. Redeliveries count once. Disagreeing durations
leave an identity untimed. The third replay substitutes a foreign untimed row
while preserving both counts and observed time.
