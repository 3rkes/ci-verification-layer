# Offline safety-net alert payloads

From the repository root, render the synthetic scenario with
`python3 services/safetynet/alertfixture/fixture.py`. To check its exact stdout in Bash:

```bash
(set -o pipefail; cd services/safetynet/alertfixture && python3 fixture.py | diff -u expected.jsonl -)
```

A successful check exits 0 with empty output. The first two input rows deliver
the same skipped failure twice. The later attempt fails the same test at the
same revision and produces a second confirmed miss. Its culprit is pending.
A selected failure and a skipped passing test produce no alert. The missing
night has an unknown miss total.

The fixture models one repository and takes the overdue night and attribution
as given. It writes local stdout only. These examples verify payload shape and
occurrence counting. Detection timing, causal inference, delivery and real miss
rates require separate evidence. Shadow CI discovers the package manifest and runs
the same byte comparison using Node's built-in test runner. To reproduce
that check offline from the repository root:

```bash
npm_config_offline=true bash .github/scripts/run-area-tests.sh services/safetynet/alertfixture
```
