# Waste report units

From the repository root, run the acceptance cases offline with Node 22.

```sh
cd dashboard/wasteunitscontract
node --test report.test.js
node show.js
node show.js --json
```

Two synthetic jobs overlap. They occupy runners for 13 runner-minutes over 8 elapsed minutes. The 3 runner-minute scenario is an independent fixture input. Only the observed quantities appear in the chart data, each with its own unit and definition.
