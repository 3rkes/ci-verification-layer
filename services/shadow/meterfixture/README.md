# Synthetic shadow meter fixture

Run from the repository root with the shadow area's manifest runner.

```sh
npm_config_offline=true .github/scripts/run-area-tests.sh services/shadow/meterfixture
```

Each of ten synthetic PRs has seven parallel shards on one SKU. Each keeps
a 61-second test and omits a 58-second test. An eighth parallel job keeps its
120-second test. All eight jobs round up individually to two minutes on both
sides. Wall time stays at 120 seconds. Omitted test work totals 406 seconds
per PR and 4,060 seconds across ten complete PRs.

The ten PRs use 160 modeled job-minutes on each side. Adding a 16-minute nightly
only to the selected side gives 160 → 176. Including the same nightly on both
sides gives 176 → 176. An incomplete comparison contributes neither a PR nor
test seconds. All values are synthetic. Invoice cost is unknown.

The fixture checks observed test IDs for each job against the full suite
and the independent selection plan. A selected shard missing its expected
`keep` result leaves omitted work unknown, even when the job itself is
present. Its complete full-side evidence still contributes 16 observed
baseline job-minutes to the separate baseline total.
