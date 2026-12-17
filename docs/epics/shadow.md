# Shadow reporting · [#1457](https://github.com/3rkes/ci-verification-layer/issues/1457)

**2026-12-17** — Recorded comparison remains blocked. [#65](https://github.com/3rkes/ci-verification-layer/pull/65) verified no eligible PRs under [#44](https://github.com/3rkes/ci-verification-layer/issues/44). [#107](https://github.com/3rkes/ci-verification-layer/pull/107) preserves confirmed misses in partial synthetic windows. Neither establishes a real miss rate.

## Next actions

1. For [#44](https://github.com/3rkes/ci-verification-layer/issues/44), independently match decision base/head and tested tree to complete inventory, run, attempt, durations, original failures and retries. Keep gaps visible and withhold rates without eligible comparisons.
2. Under [D15 and D15a](../decisions.md#d15--offline-replay-of-existing-ci-in-this-repository), limit [#236](https://github.com/3rkes/ci-verification-layer/issues/236) to bounded private preflight and eligible offline replay of existing evidence here. No dispatch, uploads, workflow changes or publication.
3. Once qualified, verify exact-head advisory counts against every omitted failure and reconcile [#20](https://github.com/3rkes/ci-verification-layer/issues/20) over 14 days including missing runs. Live shadow requires [#44](https://github.com/3rkes/ci-verification-layer/issues/44), Action acceptance and separate owner approval.
