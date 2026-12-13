# Offline waste report

From the repository root, generate a standalone page with Node.js 18 or later.
Open the resulting local file in a browser.

```sh
node dashboard/wasteview/report.js > /tmp/waste-report.html
```

The view reads the seven display fields in each synthetic case from
`dashboard/testdata/waste-report/cases.json`. Observed metrics describe the
fixture window. Dollar estimates use assumed runner rates. Partial dollar
amounts cover only the priced minutes shown beside each subtotal. Missing
history leaves every metric unknown. A verified empty window has zero totals,
no recorded flaky tests and no denominator for agent share.

Run the fixture's independent arithmetic check and the rendered panel checks:

```sh
python3 dashboard/testdata/waste-report/check.py
node --test dashboard/wasteview/report.test.js
```

These checks establish synthetic display evidence only. Product acceptance
still requires a correct report from at least 30 days of authorized Actions
history in under 15 minutes without customer CI changes.
