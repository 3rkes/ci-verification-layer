# What roster counts tell us about agent authorship

Internal design note for #1041. Reviewed main at `6c9d74bbb6c9a62434dd560ea6d7998ba9441c38` by inspection. All examples are fictional.

## Requirement

[Product §1](../../../docs/product.md#1-waste-report) asks for the share of changes written by agents over at least 30 days of Actions history. Each eligible change counts once, regardless of delivery volume. This analysis stops at the Go output. Report contracts and presentation remain with their owners.

## Current behavior

[CountRoster and RosterCounts](../wasteagent/roster.go) validate expected IDs before counting. A blank or duplicate ID returns zero counts and an error. On success, exact ID matches feed one `Classify` call per expected change. Thus `Total = Agent + Human + Unknown`. Each delivery outside the roster increments `Unmatched` separately and leaves Total unchanged. The function returns counts and an error status only.

## Hand calculation for four changes

Following the cases in [TestCountRoster](../wasteagent/roster_test.go), take expected IDs A through D.

| ID | Delivered provenance | Counted once as |
| --- | --- | --- |
| A | agent, agent | Agent |
| B | human | Human |
| C | human, agent | Unknown |
| D | none | Unknown |

With no other deliveries, Unmatched is 0. Of 4 expected changes, **1/4 (25%)** has confirmed agent provenance. The classified subset contains only A and B, so **1/(1+1) = 1/2** answers how often an agent is confirmed *among classified changes*. It gives no evidence that the same proportion holds for C and D.

Assume each change has a binary answer to the authorship question, confirmed labels are correct, and the counts impose no further restrictions on unknown authorship. The unknown contribution can range from 0 to 2. For a positive Total, the lower bound is Agent/Total and the upper bound is (Agent + Unknown)/Total. Here the possible shares are **1/4, 2/4 or 3/4 (25%–75%)**. These are logical possibilities, with no probabilities attached. C and D remain Unknown throughout.

## When a denominator exists

Check the error before interpreting any field. Assume no extra deliveries below.

| Fictional roster and deliveries | Result | Inference |
| --- | --- | --- |
| Independently complete [E, F], one human delivery each | Success, Total 2, Human 2, Agent and Unknown 0 | Both bounds equal 0/2 = 0% under the label assumption. |
| Empty list, no deliveries | Success, all counts zero | 0/0 is undefined even if the window is known to be empty. |
| [E, E], one human delivery for E | Duplicate ID error, all counts zero | Validation failed before counting. Discard the counts. No valid denominator or evidence of emptiness. |

## Evidence gap

A successful nonempty roster supports arithmetic for that roster. Extending it to the report requires independent evidence of the repository, window boundaries, eligibility and change identity rules, and an exhaustive inventory of distinct eligible IDs covering the entire window. Reconcile the expected roster against that inventory in both directions and account for any collection gaps or unmatched deliveries. Equal totals alone cannot detect a substituted ID.

For example, if G was omitted from both the roster and deliveries, the E and F output would still have Unmatched = 0. The counts alone cannot prove completeness or justify a window-wide 0% claim. Even with completeness established, resolving unknown authorship requires evidence beyond these counts.

[D6](../../../docs/decisions.md) and #44 remain in force. This inspection provides no replay or measured savings evidence.
