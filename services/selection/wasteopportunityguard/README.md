# Synthetic waste opportunity guard

This offline report fixture groups nine synthetic occurrences of the same test across nine runs. Verified observations remain visible. Candidate status describes historical work and carries no test execution recommendation.

| Synthetic bucket | Expected occurrences | Synthetic count |
| --- | --- | ---: |
| Candidate | run1/testA (ordinary, proved disjoint) | 1 |
| Ineligible | run2/testA (config), run3/testA (lockfile), run4/testA (CI), all proved disjoint | 3 |
| Unknown | run5/testA (ambiguous scope), run6/testA (incomplete scope), run7/testA (missing relationship) | 3 |
| Observed | run8/testA (config), run9/testA (ordinary), both verified | 2 |

Run from the repository root with Go and its race detector available:

```sh
(cd services/selection && go test -race -count=1 -v -run '^TestSafetySensitiveWasteCandidates$' ./wasteopportunityguard)
```

The Selection workflow runs this fixture through the existing Selection Go module.
