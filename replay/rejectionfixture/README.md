# Synthetic replay source exclusions

The hosted GitHub Actions job `shadow` discovers this package via
`.github/scripts/run-area-tests.sh`. To reproduce its named tests locally, run
`.github/scripts/run-area-tests.sh replay/rejectionfixture` from the repository root.

Each fixture supplies invented public visibility marks, an expected and observed
tree, an independent suite manifest, expected attempt counts and observations.
The report keeps the evidence and all failed gates for every candidate. Counts
use distinct repository/PR pairs. A PR enters the eligible count when at least
one candidate passes all four gates.

Real event-to-tree binding, source visibility, completeness of actual manifests
and retry ledgers, downloads, and integration with recorded-history replay are
unverified. These fixture counts provide no measured savings or miss rate.
