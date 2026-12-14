# Independent execution inventory

From `services/selection`, run `go test -count=1 -v ./wasteexecutoracle -run '^TestIndependentExecutionInventory$'`.

The fictional roster identifies executions by runner cell and exact test name. Amber and blue each run `parse` for seven seconds. Blue also executes `empty` for a measured zero seconds. An absent blue `parse` receipt leaves its duration unknown. Replacing it with a cached receipt or another cell's execution restores the raw fourteen-second total while leaving the expected execution unverified. Reordering and replaying an identical receipt preserves the complete set of observations.

These seconds belong only to the offline fixture.
