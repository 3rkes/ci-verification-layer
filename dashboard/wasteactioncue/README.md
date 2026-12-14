# Investigating a repeated job

This internal, offline fixture uses invented job records on one fictional change.
Ash and elm name the same job. Compare their triggers to investigate the repeat.
The verified roster includes oak, a different job. Unknown means roster completeness
is unknown. Unverified means a roster was supplied but its completeness was never
confirmed. Both cases withhold the count and share.

From this folder with Node 22, run:

```sh
node cue.js verified text
node cue.js verified json
node cue.js unknown text
node cue.js unverified json
node --test cue.test.js
```

Each scenario accepts either format. From the repository root, run the Platform
suite with `.github/scripts/run-area-tests.sh services/wastereport services/ingest dashboard infra db`.
