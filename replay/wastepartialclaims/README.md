# Reviewing a recommendation with missing job evidence

This design-only review uses one invented run attempt. Its complete job roster gives each job a unique ID and a group. The partial detail records supply elapsed minutes and test outcomes for the same attempt.

| Group | Roster IDs | Detail records |
| --- | --- | --- |
| Unit | U1, U2 | U1 ran 3 minutes and passed. U2 ran 5 minutes. Its only test was marked flaky and would have been skipped by the synthetic selection decision (no mapped changed path). The full run verified that test failed. |
| Integration | I1 through I8 | None supplied. |

## Hand review

1. Match detail records to roster IDs. Unit has 2 of 2 records. Integration has 0 of 8 and accounts for 8 of the 10 expected jobs. Its membership is known from the roster. Its duration and outcomes are unknown.
2. Sum the two observed durations: 3 + 5 = 8 job-minutes for Unit. Count U2 as one verified miss and retain its flaky label. The eight missing records leave the total miss count open.
3. Evaluate each proposed conclusion against those same observations.

| Proposed conclusion | Review result | Grounds |
| --- | --- | --- |
| Gather the eight missing Integration detail records for this attempt and reconcile their IDs against I1 through I8. | Accept | The roster identifies the exact evidence gap. This step requires no estimate of its impact. |
| Rank Unit first by job-minutes. | Reject | Both 4 and 16 total Integration job-minutes fit the missing details. Unit would rank first in one case and second in the other. |
| Record the 8 observed Unit job-minutes as savings. | Reject | The durations measure work that ran. There is no measured avoided work, and the synthetic selection would have missed U2's failure. |

Exact result: one evidence-gathering step accepted, two claims rejected, one verified flaky miss counted. All three judgments can be reproduced from the table without collecting data.
