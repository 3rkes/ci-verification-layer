# Standalone P1 report: interrupted discovery and proven empty history

This paper worksheet uses invented acquisition records. All three cards concern the same synthetic repository `fixture/quiet` and UTC interval [2026-11-01T00:00:00Z, 2026-12-01T00:00:00Z). Labels and line encodings belong to this exercise only.

## Input cards

Start each card with a fresh ledger. Retention covers the interval and relevant older parents. The first discovery page contains no parent and advertises another page. No job has been observed.

| Card | Next event |
| --- | --- |
| T | The simulated reader times out before receiving the continuation. |
| Q | The simulated reader receives a quota refusal for the continuation. |
| E | The continuation succeeds and terminates discovery. One older parent is present. Both the attempt-specific and run-wide job listings for that parent terminate with empty identity sets. All parents and attempts are accounted for. |

## Exact offline reproduction

Use only the cards, paper and a pencil. Cover the answer key. For each card, write three entries on separate lines: private diagnostic, public verdict and eligible native report contents.

1. Follow discovery until a terminal page or interruption. On interruption, copy just the fixed cause token (`TIMEOUT` or `QUOTA`) to the private diagnostic, followed by LF. Discard any incidental detail. Write exactly `FAIL` followed by LF as the public verdict and withhold both report artifacts. Stop processing that card.
2. For terminal discovery, check retention, older-parent coverage and termination and agreement of both job identity sets. For card E, count the union of those sets and sum durations over its members. Record that count and sum independently in the text and JSON report columns on the paper. Record actual billing as unknown. Leave the diagnostic empty and write exactly `PASS` followed by LF as the separate verdict.
3. Uncover the key. Compare each entire verdict and diagnostic, including the terminating LF (empty means zero bytes). Check report eligibility and both native views separately.

## Independently specified answer key

| Card | Private diagnostic bytes | Entire public verdict bytes | Native report expectation |
| --- | --- | --- | --- |
| T | TIMEOUT + LF | FAIL + LF | Neither text nor JSON is eligible. The continuation is unresolved. |
| Q | QUOTA + LF | FAIL + LF | Neither text nor JSON is eligible. The continuation is unresolved. |
| E | empty | PASS + LF | Both views describe a verified empty cohort. Text shows observed and full job counts of 0, observed and full duration of 0 seconds, and unknown actual billing. JSON has numeric zeros for those counts and durations and null for actual billing. |

## Negative expectations

Repeat from each original answer, making one substitution at a time.

- For **each** refusal append a zero to the public verdict, then separately append the private cause. Reject all four copies by whole-line comparison. Even a count of zero or a spelled-out numeric claim changes the verdict.
- Exchange the private lines between T and Q while preserving their public lines. Reject both mismatched diagnostics. Append a made-up detail to either private line and reject the changed line.
- Give T or Q the empty report from E. Reject both because the unseen continuation could contain members. A successfully read first page establishes neither full membership nor a zero-duration total.
- For E, replace the full duration with unknown in text alone, then replace the JSON full duration with null in a fresh copy. Reject both: the complete, empty roster proves the empty sum in each view. Replacing unknown billing with zero also fails in either view.

This is synthetic acceptance evidence. The worksheet makes no quota estimate and supplies no measured provider behavior, runtime result or benchmark timing.
