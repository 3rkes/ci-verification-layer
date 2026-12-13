# Synthetic capture audit

All records belong to the single half-open UTC interval in fixture.json. In delivery order, repository A revision 1 contributes page 1, repository B revision 1 contributes page 2, then A revision 2 contributes pages 2 and 1. Each manifest expects both numbered pages. Page identity includes repository and revision within the fixed window.

| Capture | Hand-counted observed job seconds | Missing pages | Whole-window job seconds |
| --- | --- | --- | --- |
| A, revision 1 | 60 + 90 = 150 | 2 | unknown |
| B, revision 1 | 600 | 1 | unknown |
| A, revision 2 before page 1 | 120 | 1 | unknown |
| A, revision 2 complete | 120 + 60 + 75 = 255 | none | 255 |

The last delivery makes revision 2 eligible to supersede revision 1 for A. Looking up revision 1 still returns its original partial view. The test expectations are literal values from the arithmetic above.

From the repository root, run the normal replay area and the named tests offline:

```sh
npm_config_offline=true GOPROXY=off GOTOOLCHAIN=local bash .github/scripts/run-area-tests.sh replay
node --test replay/wastecaptureoracle/capture.test.js
```

The shadow workflow discovers both cases through replay's npm test script. Hosted execution evidence belongs to the PR check for the tested commit.

Observed durations are measured fields in invented records. This fixture produces no estimate. Missing total duration is unknown (null). The example assumes unique, valid pages and complete job durations on each delivered page. It exercises capture compatibility and supersession only. It provides no production, billing, selection-savings or #44 evidence.
