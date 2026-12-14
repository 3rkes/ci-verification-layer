# What a terminal receipt proves

This paper fixture asks whether two corroborated job rows account for a full 30-day window. A terminal receipt establishes that the listing ended. Historical coverage also depends on which records survived and which parent runs the listing could reach.

## Evidence shared by both cases

Use the fictional repository `paper/ci` and the half-open UTC window `[2026-11-01T00:00:00Z, 2026-12-01T00:00:00Z)`. Count the full measured duration of jobs whose start lies in the window, including jobs of attempts whose parent run was created earlier. A validated finish may be outside the window. The two observed jobs fall wholly inside November. All times in the table are UTC on the stated date.

| Parent / attempt / job | Start | Finish | Listing receipt |
|---|---|---|---|
| R7 / 1 / J71 | Nov 03 10:00:00 | Nov 03 10:01:00 | Page 1, continues to page 2 |
| R8 / 2 / J82 | Nov 24 11:00:00 | Nov 24 11:01:30 | Page 2, terminal |

Two independently written job cards give the same identities and intervals as the table. Each card corroborates its own row. Neither card describes any other job. Neither case supplies a report stopwatch reading.

## A. Retention independently established

A paper inventory sealed before the listing records the fixture's entire history through window close. It lists R7/1/J71 and R8/2/J82 as the only jobs starting in November. It also lists R8/1/J81, which finished on October 29. R8 was created on October 28. A separate preservation record accounts for every inventory entry through the listing date, including R8 and both attempts. Matching the November rows to this inventory establishes complete coverage for this fixture. The expected full-window total is 150 job-seconds.

## B. Retention unknown at the same terminal page

Replace only the inventory and preservation record with a note that retained records were listed and earlier records may have been deleted. The note gives no exhaustive list of older parents. R8/2 is still corroborated. A different October parent could have had a November attempt whose records disappeared before the listing. Both receipts and both job cards would then look exactly as shown. The expected observed subtotal is still 150 job-seconds. Retention, full-window coverage and the full-window total are unknown. The possible attempt contributes no invented row or duration.

## Exact paper review

1. Copy the two identities and match each to its job card. Subtract start from finish to obtain 60 and 90 seconds. Circle the terminal mark on page 2. Record two observed jobs, 150 observed job-seconds and a terminated listing in both columns A and B.
2. In A, cross off the October-only J81 and match every remaining inventory entry by parent, attempt and job. Record complete fixture coverage and 150 full-window job-seconds.
3. Cover A's inventory and preservation record. Read B's replacement note and check whether it rules out the missing October parent with a November attempt. Record unknown retention, unknown coverage and unknown full-window job-seconds. Leave both observed rows in place.
4. Record report completion time as unknown in both columns. The job timestamps measure execution of those jobs. Neither the timestamps nor the terminal mark measure elapsed time through durable report output.

The project context is the [acquisition design merged in #667](https://github.com/3rkes/ci-verification-layer/blob/963b64ac7cd5a4301f150ea1ff37e120350ff167/adapters/ci/wasteacquisitiondesign/README.md) and the [D14 independent recount requirement](https://github.com/3rkes/ci-verification-layer/blob/963b64ac7cd5a4301f150ea1ff37e120350ff167/docs/decisions.md#d14--one-public-waste-report-acceptance-run).
