# When can a selector review use simulated evidence?

## The recorded decision

The first selector had no previous version. For the code review of [issue #4](https://github.com/3rkes/ci-verification-layer/issues/4), D6 accepted an explicitly simulated before/after comparison. [PR #33](https://github.com/3rkes/ci-verification-layer/pull/33) compared direct coverage with direct coverage plus reverse imports on Go, Python and TS/JS fixtures. Each fixture reported one modeled skipped failure with direct coverage and zero with reverse imports. Those counts describe the scripted cases only. The exception applied once, to that implementation’s code review. [D6, line 11](https://github.com/3rkes/ci-verification-layer/blob/a18b6d0ffb16dc1afcc731ac986bdfc58852d684/docs/decisions.md#L11)

## Two reviews of one fictional case

On paper, take a complete diff changing `price`. The suite has two tests. Neither recently failed or carries an always-run marker. Assume ordinary source files, complete coverage data and sufficient confidence.

| Test | Observed coverage in the fixture | Scripted full-suite outcome |
| --- | --- | --- |
| `unit_price` | `price` | pass |
| `checkout_total` | `checkout`, which imports `price` | fail |

1. **First-selector review.** Under direct coverage, circle `unit_price`. Write “no direct coverage of the changed path” beside the skipped `checkout_total`. Intersect the skipped set with the scripted failures to find one simulated miss. Follow the reverse import from `price` to `checkout` and circle both tests. The skipped set is empty, giving zero simulated misses. A fixture assertion expecting those two counts passes. D6 allowed this kind of evidence for the historical bootstrap review.
2. **Later logic review.** Suppose a candidate follows only the first reverse-import edge. Repeat the same steps against the prior transitive selector. Both circle both tests on this one-edge fixture and both yield zero simulated misses. The fixture passes even though it cannot distinguish the two algorithms on a longer chain. The review packet has no independently recorded full-suite results. Mark the recorded comparison **missing** and hold the logic change. Recorded misses and savings are unknown in both arms.

## Evidence still required

Dot 4’s open, blocked [issue #44](https://github.com/3rkes/ci-verification-layer/issues/44) tracks the real-history corpus and first baseline qualification. Its checklist requires 500+ eligible PRs across the launch languages, surveyed and eligible counts, and reasons for gaps. For a later change, replay the previous and proposed selectors on the same eligible observations, binding each to its repository, PR, exact revisions, run, attempt and test identity. Compare skipped tests, estimated minutes and every skipped failure occurrence before and after. A newly missed occurrence fails the gate even if the aggregate count stays flat. Missing outcomes leave the comparison incomplete.

D9 limits #44 collection to approved public read-only evidence and normalized fields. D11 records that the metadata survey yielded zero eligible PRs out of 600. Its narrow exception covers GitHub’s anonymous redirect for already-published JUnit XML or JSON, with bounded inert parsing and no credential forwarding or raw retention. Neither decision waives D6. This review uses only repository evidence and the fictional table. [D9, line 14](https://github.com/3rkes/ci-verification-layer/blob/a18b6d0ffb16dc1afcc731ac986bdfc58852d684/docs/decisions.md#L14) · [D11, line 16](https://github.com/3rkes/ci-verification-layer/blob/a18b6d0ffb16dc1afcc731ac986bdfc58852d684/docs/decisions.md#L16)

The runtime contract still requires coverage, recent failures and user-designated tests to run, and a reason for every skip. Configuration or lockfile changes, uncovered new or unknown code, low confidence, incomplete diffs, errors and the three-second timeout require a full suite. The design-partner targets are at least 50% median savings and fewer than one miss per 500 PRs. This inspection establishes no qualification or savings and authorizes no shadow activation. [Selection requirements and acceptance targets, lines 21–34](https://github.com/3rkes/ci-verification-layer/blob/a18b6d0ffb16dc1afcc731ac986bdfc58852d684/docs/product.md#L21-L34)
