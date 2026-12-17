# Runner evidence and native Action · [#1458](https://github.com/3rkes/ci-verification-layer/issues/1458)

**2026-12-17** — Full-run per-test coverage and trusted native execution remain unverified. [#1258](https://github.com/3rkes/ci-verification-layer/pull/1258) separates pytest phases in fixtures. [#14](https://github.com/3rkes/ci-verification-layer/issues/14#issuecomment-7656060276) documents a Vitest teardown failure missed before retry. [#38](https://github.com/3rkes/ci-verification-layer/pull/38) reports local Go outcomes. [#137](https://github.com/3rkes/ci-verification-layer/pull/137) exercises offline checkout binding only.

## Next actions

1. Integration owner should check owned [#13](https://github.com/3rkes/ci-verification-layer/issues/13) pytest, [#14](https://github.com/3rkes/ci-verification-layer/issues/14) Jest/Vitest and [#15](https://github.com/3rkes/ci-verification-layer/issues/15) Go fixtures against native exits, independent inventory, finalized retries and per-test coverage. Flag missing evidence.
2. Only with approval, validate recorded outcomes and coverage against exact tested head, run and attempt. Keep tests in the owning repository and retain every failure.
3. Hold [#12](https://github.com/3rkes/ci-verification-layer/issues/12) native `uses:` activation for owner authorization. Then verify trusted-head binding and full-suite fallback on uncertainty, errors, low confidence or a three-second timeout without new permissions.
