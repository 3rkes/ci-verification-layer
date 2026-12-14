# Independent control and target captures

Both synthetic reports claim eight runs and zero failures per role. Both report 120 elapsed seconds for the control and 90 for the target. The fixture treats these as reported summary fields. Capture IDs name original acquisitions and survive copying or relabeling.

| Report | Control source | Target source | Expected provenance decision |
| --- | --- | --- | --- |
| Independent | capture-A | capture-B | Admit the comparison |
| Reused | capture-A | capture-A | Reject the comparison |

Review each pair of original source IDs before interpreting the apparent 30-second improvement. In the second report the target summary claims 90 seconds while citing the same acquisition as the control. Matching counts and plausible elapsed values cannot supply an independent target. Missing provenance leaves independence unknown. The reported zero failures are explicit fixture values.

From `replay/`, run `npm test` for existing discovery or `node --test wastecontrolquestion/control.test.mjs` for the three named checks. The exercise verifies provenance decisions only. Actual capture authenticity and real report completion time remain unverified.
