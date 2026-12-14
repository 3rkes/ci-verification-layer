# Waste report evidence sidebar

From this directory, run `npm test` with Node 22.6 or later. Run
`npm run --silent preview > /tmp/waste-evidence.html` and open the HTML file
locally to read both fictional examples. The fixture uses built-in modules only.

The partial example includes 61 initial job-seconds and two retry job-seconds.
The control checks the same 30 days and finds zero jobs. Each example groups
its labels and values in a semantic definition list. The tests check these
relationships in the emitted markup without relying on row order or color.

From the repository root, run the Platform entry point:

```sh
.github/scripts/run-area-tests.sh services/wastereport services/ingest dashboard infra db
```
