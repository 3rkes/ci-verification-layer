# Synthetic job timing scope

Team-authored Go fixture for issue #337. The independent job record identifies a repository, run, attempt and job. Its wall spans [100, 110) seconds. Each test occurrence supplies its own binding and interval.

Two overlapping occurrences contribute 8 and 6 seconds of measured test work. A third occurrence contributes a measured zero. Four observations remain unknown: one crosses the wall, one starts at its exclusive end, one belongs to another job and one lacks a binding. An absent occurrence has no entry in either bucket. The 14 seconds of observed work and 10 seconds of wall time measure different things. The partial report makes no completeness, billing or savings claim.

From the repository root:

```sh
.github/scripts/run-area-tests.sh services/selection services/model
(cd services/selection && go test -race -count=1 -run '^TestExactJobTimingScope$' -v ./wastetimingscope)
```

Hosted selection package: `github.com/3rkes/ci-verification-layer/services/selection/wastetimingscope`.
