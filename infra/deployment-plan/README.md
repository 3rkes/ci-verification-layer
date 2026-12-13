# Single-region offline planning inputs

From this directory run `python3 preflight.py inputs.json` with Python 3.
Valid input prints a deterministic JSON worksheet. Invalid input exits 2.
Run `python3 -B -m unittest discover -v` here for CLI tests. Both use the standard library.

The fixture models one hypothetical month. Edit the whole-unit usage quantities
to explore sizing. Instance-hours are aggregate hours across instances per
service; GiB-months are average stored GiB over the month. Traffic and operation
counts are monthly. Every rate, subtotal and total stays unknown. Once the owner
selects a provider and US region, the Lead must select service tiers, redundancy,
retention and backup policy, reconcile bundled usage, and add missing line items
(e.g. monitoring, load balancing and I/O). Using dated rates in one currency,
multiply each billable quantity by its matching unit price and sum subtotals.

The topology describes potential consumers only. The local review needs zero
credentials and grants zero permissions. App-to-ingest forwarding stays disabled;
queue implementation, authentication boundaries and role bindings need Lead
review. D8 limits the App to metadata, PR and Actions reads plus its own advisory
check writes for shadow reporting. Waste reporting needs no check writes.

Reconcile database interfaces after #25 merges. Provider, region, spend and
provisioning time each need a separate owner decision under O4. Lead review and
a priced worksheet for owner approval are outstanding. This directory contains
no provider adapter, state backend, deployment command or live integration.
