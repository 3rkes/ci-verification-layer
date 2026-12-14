# Synthetic occurrence coverage

The team-authored fixture declares four test executions before supplying observations. Job, test name and attempt identify each execution. The mixed case expects one covered, one observed disjoint, one observed unknown and one unobserved occurrence. A repeated observation and an observation for a foreign retry leave that denominator at four.

Conflicting observations count as unknown. Completeness requires a nonempty roster with a known classification for every occurrence. A verified zero disjoint count additionally requires all occurrences to be covered. These assertions describe only the synthetic roster.

From the repository root, run:

```sh
(cd services/selection && go test -count=1 -v -run '^TestExactOccurrenceCoverage$' ./wasteattributioncoverage)
.github/scripts/run-area-tests.sh services/selection services/model
```

The hosted selection job exercises `github.com/3rkes/ci-verification-layer/services/selection/wasteattributioncoverage` through the same area script.
