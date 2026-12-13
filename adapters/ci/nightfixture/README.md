# Scheduled-run metadata fixtures

`Observe` compares a caller-approved target with an independent synthetic
snapshot. The producer supplies the actual repository, workflow ID, tested
revision, runner, event and attempt start time on each row. A customer-owned
scheduled workflow has event `schedule`. All comparisons are exact and
case-sensitive. Use synthetic identifiers only.

Run the fixture tests from the repository root with an installed Go 1.23+
toolchain and a writable local Go build cache.

```sh
cd adapters/ci/nightfixture
GOWORK=off GOTOOLCHAIN=local GOPROXY=off GOSUMDB=off go test -count=1 -v ./...
```

## Input bounds

- One in-memory snapshot per call, with at most 4,096 rows before deduplication.
- Identifiers contain 1–256 ASCII bytes from `A-Z`, `a-z`, `0-9`, `.`, `_`,
  `/` and `-`. Revisions and attempt IDs are opaque. Optional outcome uses
  the same alphabet when present.
- Timestamps have the exact whole-second form `YYYY-MM-DDTHH:MM:SSZ`.
  The target requires `StartUTC < EndUTC`. Attempt start at the lower bound
  qualifies. Attempt start at the upper bound falls outside the window.
- `Complete` describes delivery of candidate metadata only. An explicit
  empty slice can establish an empty snapshot. A nil slice leaves delivery
  unverified.

## Result interpretation

| State | Meaning |
| --- | --- |
| `empty` | Complete valid snapshot with zero matching attempts. Nightly evidence is outstanding. |
| `unique` | Exactly one candidate matches the current complete snapshot. |
| `ambiguous` | Multiple distinct attempts match. All are returned. |
| `conflict` | Complete rows disagree under one `(repo, run ID, attempt ID)` identity. Disputed identities are withheld. |
| `invalid` | Invalid target, malformed metadata or exceeded input bound. Discard the observation. |
| `insufficient` | Incomplete delivery, absent row list or missing required candidate field. Reconcile again. |

Invalid input takes precedence, followed by conflict and insufficient
evidence. For conflict and insufficient evidence, the returned slice retains
independently observed, undisputed matches. Its length cannot establish
unique attribution. The snapshot-wide checks intentionally apply before
filtering to the approved target.

Identical rows deduplicate. Results sort lexically by run ID and attempt ID.
A later complete snapshot can change a unique observation to ambiguous.
Outcome never breaks a tie. The fixture only observes metadata and makes
no assertion about executed tests, completion, or misses. It has no network,
dispatch, persistence, or execution integration.
