# TypeScript waste report page

From the repository root, use Node.js 22.6 or later to render a synthetic report
as a standalone page and open the local HTML file in a browser.

```sh
node --experimental-strip-types dashboard/report-page/page.ts partial_rates > /tmp/ci-waste-report.html
npm --prefix dashboard/report-page test
```

Choose `complete` (default), `partial_rates`, `missing_history` or `known_empty`.
The fixture adapter reads the preformatted `expected` fields defined by the
[fixture contract](../testdata/waste-report/README.md). The page follows the
[offline evidence panel](../wasteview/README.md) for observed and estimated
metrics. Live report input depends on #24.
