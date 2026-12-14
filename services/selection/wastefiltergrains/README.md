# Nested timing receipts

This offline Go test uses one synthetic job, its independently recorded wall-clock window [100, 160), and an independent manifest of two serial tests. All timestamps are seconds on the same clock. Each receipt identifies its parent job and test. The fixture makes no selection or savings decision.

| Case | Observed job | Unassigned | Evidence |
| --- | ---: | ---: | --- |
| Complete | 60 s | 25 s | Alpha [105, 120) and beta [130, 150) account for 35 s inside the job. The uncovered intervals measure 5 + 10 + 10 s. |
| Missing beta | 60 s | Withheld | The manifest expects beta, whose receipt is absent. |
| Overlap | 60 s | Withheld | Beta [115, 135) overlaps alpha in a declared serial run. |
| Foreign job | 60 s | Withheld | Beta belongs to job-B. |

The job window supplies the observed total in every case. A withheld remainder has no numeric value. Unassigned time identifies no particular activity.

From the repository root, run the four named cases and the owning workflow entry point:

```sh
(cd services/selection && go test -count=1 -v ./wastefiltergrains)
.github/scripts/run-area-tests.sh services/selection services/model
```
