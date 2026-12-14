# Synthetic trigger comparison

From the repository root, reproduce both views and run the acceptance cases offline with Node 22:

```sh
cd dashboard/wasteactioncomparison
node investigation.js text
node investigation.js json
node investigation.js text equivalent.json
node investigation.js json equivalent.json
node --test investigation.test.js
```

The two job records are invented. The optional review file independently asserts equivalence for a specific pair of run attempts. The investigation prints its finding and review ID only when both attempts match. The Platform area runner discovers this package through its test script.
