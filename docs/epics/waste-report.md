# Standalone waste report · [#1456](https://github.com/3rkes/ci-verification-layer/issues/1456)

**2026-12-17** — Real 30-day accuracy and delivery under 15 minutes remain unverified. [#391](https://github.com/3rkes/ci-verification-layer/pull/391) reports a pinned synthetic assembly. Its manifest cannot fill missing native fields. [#408](https://github.com/3rkes/ci-verification-layer/pull/408) is **held**. It serves only as a historical fixture reference. Never use it as an implementation route or branch base. Partial history leaves full duration and billing unknown.

## Next actions

1. Native fields for #392 require a separately approved typed contract for repository, time window and retries. Use only the existing authorized toolchain. Integration and reporting owners must verify the combined pinned outputs against independent scope, roster and retry checks before declaring [#391](https://github.com/3rkes/ci-verification-layer/pull/391) and [#392](https://github.com/3rkes/ci-verification-layer/issues/392) ready.
2. Keep [#283](https://github.com/3rkes/ci-verification-layer/issues/283#issuecomment-7798666799) synthetic provenance separate. Wait for Claude’s separate design approval before implementing or running the fixture-only local transport.
3. Only after both readiness gates, follow [D14](../decisions.md#d14--one-public-waste-report-acceptance-run) once, anonymously and read-only, on one public OSS repo and this control over identical fixed UTC bounds. Recount independently, mark mismatches unknown and keep captures local. Share only pass/fail and timing.
