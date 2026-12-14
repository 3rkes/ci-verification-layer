# Evidence-mode refusal worksheet (#759)

This offline paper exercise classifies a single synthetic handoff. PASS means
the specimen passed this worksheet. The [handoff proposal](../../../docs/waste-evidence-handoff-proposal.md)
provides the scope and roster comparison rules. The version, numeric bound,
and exit codes below are choices local to this exercise.

## Fixed output contract

Evaluate the gates in order and stop at the first failure. The diagnostic
column is the entire private stderr line (ASCII token followed by LF).
Success has empty stderr. Exit codes are private. On refusal the modeled
renderer has empty stdout and neither native artifact is eligible for release,
including a first artifact staged successfully before the second failed.

| Gate | Failure condition | Private diagnostic | Exit |
|---|---|---|---:|
| Version | Envelope version differs from the supported specimen version | VERSION | 2 |
| Reconciliation | Exact repository or half-open UTC bounds differ from request, or execution roster or per-row evidence differs from capture | RECONCILIATION | 3 |
| Range | Any duration or exact observed sum falls outside the inclusive worksheet range | RANGE | 4 |
| Storage | Either native artifact fails staging, sync or verified readback | STORAGE | 5 |
| All gates pass | Both independently checked artifacts are eligible together | (empty) | 0 |

The separate public verdict record is exactly one ASCII line: PASS followed
by LF for acceptance, FAIL followed by LF for every refusal. Serialize only
that literal. Never append an exit code, diagnostic, exception, identifier,
offending value, artifact location, or native output to the verdict.
The private diagnostic likewise has no variable fields.

## Exact offline reproduction

Use pencil and paper. Start each row below from this same baseline, applying
only the listed edits. Use the independent request for synthetic repo A over
[2026-11-01T00:00:00Z, 2026-12-01T00:00:00Z). The independent capture has
partial traversal and two unpriced executions in that scope: (run K, attempt
1, job J) took 7 ns, and (run K, attempt 2, job L) took 5 ns verified retry.
The first execution is a verified first attempt. The candidate initially
matches the request and capture exactly. Version 1 alone is supported.
Use whole nanoseconds from zero through M = 2^63 - 1 inclusive. Both native
views initially stage, sync and read back correctly. All storage events here
are stipulated observations on paper.

1. Check version, then compare the scope tuple and the private row identities
   and evidence one by one. Preserve the upper endpoint as exclusive.
2. Add durations as exact integers. For the baseline the independent sum is
   7 + 5 = 12 ns, including 5 ns retry. Check both native views separately
   against that scope, partial coverage, two rows, 2/2 timed, 0/2 priced
   and these exact subtotals. Full count, full duration and billing remain
   unknown (explicit nulls in JSON).
3. Check both storage observations. Write the private diagnostic and exit
   on one sheet and the public verdict alone on another. Compare each with
   its own answer column below. Repeat from baseline for every row.

| Case and edit | Independent deciding observation | Expected private line / exit | Expected public line |
|---|---|---|---|
| Baseline | 12 is in range and both artifacts survive readback | empty / 0 | PASS |
| Unsupported: set candidate version to 91 | 91 differs from 1 | VERSION / 2 | FAIL |
| Scope: advance only candidate end by 1 ns | Same 12 ns, different interval | RECONCILIATION / 3 | FAIL |
| Roster: replace only candidate job L with job Q | Same 12 ns, one expected identity missing and one extra | RECONCILIATION / 3 | FAIL |
| Boundary: in both capture and candidate change first duration to M - 5 | 9223372036854775802 + 5 = 9223372036854775807; retry stays 5 | empty / 0 | PASS |
| Overflow: in both change first duration to M - 4 | Both rows fit individually; 9223372036854775803 + 5 = 9223372036854775808 | RANGE / 4 | FAIL |
| Storage: text verified, JSON readback fails with a synthetic path in its exception | Zero eligible pairs even though the first artifact verified | STORAGE / 5 | FAIL |
| Precedence: apply unsupported and storage edits together | Version check stops before storage | VERSION / 2 | FAIL |

For the two boundary rows use the edited sum when checking the views.
Compare the complete output lines including their terminators. In particular,
the two reconciliation cases must be indistinguishable in both output records,
and the storage case must discard the entire exception. This exercise ends with
the synthetic verdict. Runtime behavior, durable I/O and D14 timing require
separate evidence.
