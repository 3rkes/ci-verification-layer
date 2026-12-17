# Selection replay · [#1461](https://github.com/3rkes/ci-verification-layer/issues/1461)

**2026-12-17** — Median savings of at least 50% and fewer than one miss per 500 PRs remain unmeasured. [D6](../decisions.md) limits [#33](https://github.com/3rkes/ci-verification-layer/pull/33) synthetic comparisons to first-selector review. [#65](https://github.com/3rkes/ci-verification-layer/pull/65) found no eligible recorded PRs for [#44](https://github.com/3rkes/ci-verification-layer/issues/44). Private [#236](https://github.com/3rkes/ci-verification-layer/issues/236) replay cannot clear that gate.

## Next actions

1. Replay owner must independently qualify at least 500 PRs across all three launch languages under [#44](https://github.com/3rkes/ci-verification-layer/issues/44) using approved read-only sources, exact revisions, complete inventories and attempt-level outcomes including retries.
2. Audit [#7](https://github.com/3rkes/ci-verification-layer/issues/7) against complete diffs. Preserve affected, mandatory and recently failed tests and every skip reason. Require full runs on config changes, unknown coverage, uncertainty, error or three-second timeout.
3. Before further logic changes or shadow use, compare recorded before/after minutes and all missed occurrences with denominators and gaps. Require separate owner approval for activation or reporting and actual partner measurements to assess targets.
