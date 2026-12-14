# Synthetic waste summary handoff

Read `summary.txt` for the complete fictional handoff. A fixture manifest attests
four jobs for the single run attempt shown. The three observed jobs have durations
of 5 minutes, 7 minutes and unknown. Cost is unknown for the whole scope.

From the repository root, reproduce the byte comparison and excerpt rejection
checks offline with Node 22:

```sh
node --test dashboard/wastesummaryhandoff/summary.test.js
```

The Platform workflow discovers the fixture through its private package manifest.
