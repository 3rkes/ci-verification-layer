# Synthetic request budget control

Run `npm test` in this directory with Node 22. The fake GET transport serves independent frozen pages on symbolic paths. Discovery pins one run/attempt pair for each of two runs. For this fixture the run listing describes that same pinned attempt. Each arm has two pages, in different job order. Compare opaque job IDs exactly within each pair.

The bounded estimate is 11 dispatches: two discovery pages, one older-run control, and two pages on each of four roster paths. Complete requires terminal pages and identical ID sets on both arms for every pair. At ten dispatches the final beta attempt page is pending. Three job identities already agree. Beta's run-only ID is unconfirmed; the remaining attempt IDs, terminal marker and agreement of the full sets are unknown.

The controls exercise only this synthetic snapshot and its request allowance.
