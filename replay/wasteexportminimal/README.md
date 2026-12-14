# Minimal waste report export audit

From the repository root, run `npm --prefix replay/wasteexportminimal test` offline. The Shadow area runner discovers package.json and calls the same test script. Python 3 runs the named controls using its standard library.

The checked-in text and JSON reports describe two fictional jobs in one workflow. The audit checks each complete output against handwritten fields, scope, job IDs, durations and missing-data reasons. One job observed zero runner-seconds. The other lacks an end timestamp. Each format has separate single-field mutations for an actor and a raw log reference.

This fixture audits synthetic downstream output only. It provides no pilot or production acceptance evidence.
