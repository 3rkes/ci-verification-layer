# Standalone waste report · [#1456](https://github.com/3rkes/ci-verification-layer/issues/1456)

**2026-12-17** — Real 30-day accuracy and delivery under 15 minutes remain unverified. [#391](https://github.com/3rkes/ci-verification-layer/pull/391) reports a pinned synthetic assembly. Its manifest cannot fill missing native fields. [#408](https://github.com/3rkes/ci-verification-layer/pull/408) for [#392](https://github.com/3rkes/ci-verification-layer/issues/392) reports scope and retry seconds in both formats on a separate fixture. Partial history leaves full duration and billing unknown.

## Next actions

1. Integration and reporting owners must verify the combined pinned outputs against independent scope, roster and retry checks before declaring [#391](https://github.com/3rkes/ci-verification-layer/pull/391) and [#392](https://github.com/3rkes/ci-verification-layer/issues/392) ready.
2. Keep [#283](https://github.com/3rkes/ci-verification-layer/issues/283#issuecomment-7798666799) synthetic provenance separate. Await Claude’s design approval before implementing the test transport or running it.
3. Only after both readiness gates, follow [D14](../decisions.md#d14--one-public-waste-report-acceptance-run) once, anonymously and read-only, on one public OSS repo and this control over identical fixed UTC bounds. Recount independently, mark mismatches unknown and keep captures local. Share only pass/fail and timing.
