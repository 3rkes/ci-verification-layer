# Why a roster change is unknown

Design by inspection for #1042, standalone waste report. Reviewed main at
[6c9d74bbb6c9a62434dd560ea6d7998ba9441c38](https://github.com/3rkes/ci-verification-layer/tree/6c9d74bbb6c9a62434dd560ea6d7998ba9441c38/services/selection/wasteagent).

## Current behavior

- [CountRoster and RosterCounts](../wasteagent/roster.go) reject whitespace-only or duplicate expected IDs with an error and zero counts. Valid IDs match exactly. Each expected change counts once, even without deliveries. Each delivery outside the roster increments Unmatched.
- [Classify](../wasteagent/classify.go) requires at least one record and unanimous literal `human` or `agent`. All other groups are unknown.
- [Diagnose](../wasteagent/diagnosis.go) returns Classify's category for one group. NoRecords means the group is empty. UnsupportedToken means any other literal occurred. MixedCategories means both supported literals occurred, even alongside an unsupported one.

## Gap

RosterCounts discards reasons. Its totals alone cannot distinguish missing records from conflicting records. Diagnose has no roster context and its flags overlap. Neither helper produces a disjoint roster breakdown.

## Proposed requirements

Use CountRoster as the reference on the same inputs. On a roster error, propagate the error and publish no breakdown. Start an empty group for every expected ID and append all exact matches, preserving repetitions. Leave foreign deliveries out of these groups and use CountRoster's Unmatched directly.

Diagnose each expected group once. Count known categories separately. For unknowns, assign empty groups to **no records**. For nonempty groups use the pair (UnsupportedToken, MixedCategories) to select **unsupported only**, **mixed only** or **both**. Neither flag on a nonempty unknown would be inconsistent with this revision. Withhold the breakdown on that condition or any failed reconciliation.

Publish only fixed numeric counters for Total, Agent, Human, Unknown, the four reason buckets and Unmatched. Require category counts to agree individually with CountRoster, Agent + Human + Unknown = Total, and the four buckets to sum to Unknown. Unmatched uses delivery units and stays outside both sums. Omit IDs, raw tokens and per-change details.

## Hand calculations with fictional inputs

The letters are worksheet labels only. Each item is one delivery to that row's ID. H means `human`, A means `agent` and X means the invented unsupported token `other`. Both passes expect exactly IDs 1 through 5.

| ID | First pass | Second pass | NoRecords | UnsupportedToken | MixedCategories | Category and bucket in both passes |
|---|---|---|---:|---:|---:|---|
| 1 | empty | empty | 1 | 0 | 0 | unknown, no records |
| 2 | X | X X | 0 | 1 | 0 | unknown, unsupported only |
| 3 | H A | H A H A | 0 | 0 | 1 | unknown, mixed only |
| 4 | H A X | H A X H A X | 0 | 1 | 1 | unknown, both |
| 5 | H H | H H H H | 0 | 0 | 0 | human, outside breakdown |

**First pass.** There are 0 + 1 + 2 + 3 + 2 = 8 matched deliveries and 0 unmatched. CountRoster gives Total 5 = Agent 0 + Human 1 + Unknown 4. The four buckets give 1 + 1 + 1 + 1 = 4. Summing flag columns gives 1 + 2 + 2 = 5 because ID 4 contributes twice.

**Second pass.** Duplicate every original delivery and add one A for foreign ID 6. Of 17 deliveries, 0 + 2 + 4 + 6 + 4 = 16 match and 17 − 16 = 1 is unmatched. Repetition preserves emptiness, token presence and unanimity. The foreign A adds no expected agent. CountRoster again gives Total 5 = Agent 0 + Human 1 + Unknown 4, now with Unmatched 1. The buckets still give 1 + 1 + 1 + 1 = 4 and the independent flags still overcount by 5 − 4 = 1.

This proposal changes neither helper. D6 and #44 remain in force.
