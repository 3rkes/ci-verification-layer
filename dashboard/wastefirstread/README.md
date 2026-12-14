# Offline waste report first read

From the repository root with Node 22, run:

```sh
node dashboard/wastefirstread/report.js partial text
node dashboard/wastefirstread/report.js partial html > /tmp/waste-first-read.html
node --test dashboard/wastefirstread/report.test.js
```

Open the HTML file locally to read the same ordered terms and values. The text
fixture fits 26 columns. Each entry represents a fictional job attempt. The
partial case has 3 attempts, 2 timed and 1 missing a duration. The observed
subtotal is 6 minutes. Using the mean of the two timed attempts for the missing
one gives a modeled total of 9 minutes. Try `zero`, `unavailable` and `empty`
in place of `partial` to compare measured zero with absent evidence.

The existing Platform job discovers this folder through its package manifest.
Its repository-root command is:

```sh
.github/scripts/run-area-tests.sh services/wastereport services/ingest dashboard infra db
```
