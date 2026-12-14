# Waste report export privacy fixture

From the repository root, run offline with Node.js (Integration uses Node 22):

```sh
cd cli/wasteexportprivacy
node --test --test-reporter=spec
```

Each case starts a fresh CLI process with an empty environment and a fictional provider response on stdin. The artifact goes to stdout. For example, from this folder:

```sh
printf '%s' '{"jobs":[{"durationSeconds":7}]}' | node export.cjs json
```

Use `text` for the two-line rendering. Both formats expose only job count and total elapsed job seconds. Durations must be nonnegative safe integers and their sum must fit in a safe integer. Invalid input yields exit status 1, empty stdout and a fixed diagnostic on stderr. The fixture performs no network, provider or history lookup.

Integration discovers the private package under `cli/` and runs its named tests via `npm test`. The assertions cover fictional inputs and this standalone renderer only. Production export privacy and hosted results require separate verification.
