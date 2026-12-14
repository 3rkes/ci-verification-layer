# Synthetic P1 observed-count acceptance control

All evidence and report specimens here are synthetic. In one repository and one UTC window, two distinct in-window job starts (A and B in run R, attempt 1) appear in both terminal listings. Retention and enumeration of current parents are verified. Neither job has an end, a measured duration or a price. The partial case lacks coverage of older parents whose retries could enter this window. The complete case has an independent exhaustive scan of those older parents with no additional qualifying jobs. Both cases use the same identities.

| Candidate | Observed rows | Full cohort total | Expected decision |
|---|---:|---|---|
| Partial text and JSON | 2 | unknown / null | Accept |
| Complete text and JSON | 2 | 2 in both | Accept |
| Partial with only the text total changed to 2 | 2 | 2 / null | Reject text |
| Partial with only the JSON total changed to 2 | 2 | unknown / 2 | Reject JSON |

In both accepted pairs, observed seconds, full duration and actual billing are unknown in text and null in JSON. Measured and priced coverage are both 0/2. The checker derives counts from the synthetic ledger independently of the candidate reports. The specimens use the field names of exactdurationrender. This is an offline acceptance control for candidate reports.

From the repository root, run the owning Platform discovery script against this component:

```sh
npm_config_offline=true bash .github/scripts/run-area-tests.sh services/wastereport/p1observedcountguard
```

Expect four named passing tests, including both rejection checks, and zero skipped.
