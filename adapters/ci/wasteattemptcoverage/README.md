# Synthetic attempt coverage

From the repository root, run `cd adapters/ci/wasteattemptcoverage && npm test`.
The in-memory reader represents one synthetic run with an original attempt
(two pages) and an expected retry (one page). Each page lookup spends one
request from the same allowance. With two requests the original confirms
eight synthetic work units, retry evidence is missing, and the global total
is unknown. Three requests cover all pages and confirm ten units.

The fixture checks the attempt and page identities and the declared next
page at every step. Only an explicit null closes the expected last page.
The roster and work units are synthetic. This offline control measures no
provider behavior or production savings and launches no CI jobs.
