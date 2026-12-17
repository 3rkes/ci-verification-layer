# Nightly safety net · [#1460](https://github.com/3rkes/ci-verification-layer/issues/1460)

**2026-12-17** — Detection and attribution within 24 hours remain unproven. [#1250](https://github.com/3rkes/ci-verification-layer/pull/1250) keeps malformed culprit evidence pending in offline alerts. [#107](https://github.com/3rkes/ci-verification-layer/pull/107) tests synthetic aggregation. Neither measures nightly performance.

## Next actions

1. With authorized evidence only, bind independent owner-scheduled full runs to actual tested SHA, expected inventory and terminal attempts. Preserve [#44](https://github.com/3rkes/ci-verification-layer/issues/44) and [D15/D15a](../decisions.md#d15--offline-replay-of-existing-ci-in-this-repository) limits. No dispatch or uploads.
2. For [#22](https://github.com/3rkes/ci-verification-layer/issues/22), trace every skipped failure including retries to a verified culprit. Record elapsed time and keep unresolved cases visible as outstanding at 24 hours.
3. Reconcile each occurrence once against the [#20 historical read design](https://github.com/3rkes/ci-verification-layer/issues/20#issuecomment-7676138943) over 14 days. Late, incomplete or missing runs leave gaps even when no misses are confirmed.
