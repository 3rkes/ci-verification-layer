# CI optimization evidence checklist

Use these synthetic cases offline. A Tier 1 run list can show repeats, cancellation labels and PR links. It cannot establish cause, PR attribution or merge status, attempt termination, verified duration, queue time, developer wait, billing or savings. Never use an author, agent identity or branch to skip verification.

For each option, fix the comparison window and eligible population before counting. Match jobs to the tested revision and attempt. Require a complete inventory and verified start and finish times for timed work. Sum concurrent jobs separately for runner time. For critical paths, use the longest chain of dependent work with available parallel capacity. Compare baseline minus modeled work over the same denominator, including unaffected cases. Never add overlapping estimates. Missing or conflicting prerequisites or an empty denominator mean **unknown — recommend no change**.

Keep workflows, required checks and independent full runs intact. Reorganize required work only with equivalent test and environment coverage. Preserve original failures, count every miss and record a reason for every skip. Run the full suite on any error, 3-second timeout, incomplete diff, low confidence, unknown or uncovered code, or build, lockfile or CI changes.

| Candidate | Tier 1 clue | Additional evidence for estimate | Metric and denominator | Uncertainty | One post-change check |
|---|---|---|---|---|---|
| Cancel superseded runs | Repeated runs with cancellation labels or PR links | Verified same-PR head order, supersession time, safe-to-stop jobs, overlap and stop latency | Avoidable runner seconds per superseded attempt | Already stopped work has no remaining tail. Protect releases and required heads. | Replay two updates and confirm only obsolete work stops while the latest head completes all checks. |
| Path-aware optional jobs | No Tier 1 signal | Complete paths including renames, dependency map, optional job inventory and timings | Optional runner seconds avoided per evaluated change | Shared inputs can affect several components. | Replay a shared input change and verify all dependent jobs run. |
| Dependency caching | No Tier 1 signal | Trusted keys by environment and lock digest, hit mix, matched install, restore and save times | Net setup seconds avoided per install job | Cold writes can outweigh hits. Stale entries can invalidate results. | Compare warm and clean installs for identical dependency trees and test outcomes. |
| Split a slow job | No Tier 1 signal | Step timings, independent stages, dependency graph, setup and transfer costs, runner capacity | Critical-path seconds reduced per workflow attempt | Another job may dominate after splitting. | Compare the reconstructed critical path with every original stage present. |
| Rerun failed jobs only | Run attempt number above one | Full retry inventory, original outcomes, unchanged inputs, dependency closure and reusable passing results with retry timings | Runner seconds avoided per full retry | Stale artifacts invalidate reuse. Include downstream jobs and retain first failures. | Replay a failed prerequisite and verify all dependents rerun with fresh outputs. |
| Sharding | No Tier 1 signal | Test inventory, per-test times, shard assignment, parallel slots, setup and result aggregation times | Elapsed execution seconds reduced per suite run | Slow shards and setup can increase total runner time. | Reconcile combined results against the full inventory for gaps, duplicates and lost failures. |
| Docs-only path rule for optional jobs | No Tier 1 signal | Complete diff, inert documentation allowlist, optional job timings and proof of no build or test consumers | Optional runner seconds avoided per docs-only change | Executable examples and generated inputs can look like prose. Keep docs checks. | Replay a prose edit plus a lockfile edit and confirm the full suite runs. |
| Matrix tuning | No Tier 1 signal | Cell timings, required platform and version map, equivalent coverage evidence and redundant optional cells | Redundant runner seconds per matrix invocation | Equal pass rates cannot prove equivalence across environments. | Compare the resulting test-by-environment inventory against every required combination. |

## Fixture A — simulated cache estimate

One synthetic day contains exactly four completed install jobs on identical clean runners with the same trusted immutable key and locked inputs. Each clean install takes 60 seconds. A matched cold trial takes 5 seconds for lookup, 60 for install and 15 for save. A matched warm trial takes 20 seconds including restore and validation. All trials produce the same dependency tree and test results. The model starts empty, runs jobs sequentially and assumes no eviction.

- Baseline setup takes 4 × 60 = 240 seconds.
- One miss and three hits take (5 + 60 + 15) + 3 × 20 = 140 seconds.
- Estimated reduction is (240 − 140) / 4 = **25 setup seconds per install job**.

This is a modeled effect only. Four misses would instead add 20 seconds per job. Check warm versus clean results before relying on the estimate. Actual savings, billing and human wait remain unknown.

## Fixture B — Tier 1 only

Two synthetic run-list rows show different runs with the same PR link. One says cancelled and one says success. Count 1 cancellation label / 2 listed runs = 50% of rows. Neither row verifies head order, supersession, termination time or a safe stop point. Both the avoidable runner seconds and the number of superseded attempts are unknown. **Unknown — recommend no change.** Keep all checks running.
